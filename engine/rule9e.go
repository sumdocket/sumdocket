package engine

import (
	"slices"
	"strings"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
)

// Rule 9E: transfer to a corporation under ITA 85(1) (decision 0048).
//
// The elected amount is the proceeds, after the statutory limits, applied
// in the statute's order: no more than the property's FMV (c); no less
// than the lesser of FMV and the cost amount, here the ACB of the units
// transferred (c.1); no less than the boot's FMV, subject to (c) (b); and
// where (c.1) and (b) both apply, the greater (e.3). Together:
//
//	proceeds = max(min(E, FMV), min(FMV, ACB), min(boot, FMV))
//
// The consideration then costs (f) boot: min(boot, FMV); (g) each preferred
// class: min(its FMV, its FMV share of max(proceeds - boot, 0)); (h) each
// common class: its FMV share of max(proceeds - boot - preferred cost, 0).
// A transfer at a loss is refused: 40(2)(g) usually denies it, and the
// engine cannot see the corporation to tell.

func (s *state) electedTransfer(it item, x event.ElectedTransfer) error {
	tp := s.ctx.accountOwner[x.Account]
	if s.classOf[it.entry.Seq] == event.Business {
		s.excluded = append(s.excluded, ledger.Excluded{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindElectedTransfer),
			Taxpayer: tp, Security: x.Security, Reasons: []cite.Code{cite.ClassBusinessExcluded},
		})
		return nil
	}
	p := s.pool(tp, x.Security)
	acb, err := p.ACB.MulQuo(x.Units, p.Units) // recordMoves refused an overdraw, so p.Units > 0
	if err != nil {
		return err
	}
	var boot money.Amount
	if x.Boot != nil {
		boot = *x.Boot
	}
	proceeds, notes := electedAmount(x.ElectedAmount, x.FMV, acb, boot)
	if proceeds.Cmp(acb) < 0 {
		return cite.ErrLossElection.Newf("seq %d: the elected amount is deemed to be %s, below the ACB %s of the units transferred: a loss on an 85(1) transfer is usually denied by 40(2)(g), which the engine cannot test (decision 0048)",
			it.entry.Seq, proceeds.Cents(), acb.Cents())
	}
	reasons := []cite.Code{cite.ClassCapital, cite.ElectedTransfer}
	if len(notes) > 0 {
		reasons = append(reasons, cite.ElectedAmountAdjusted)
	}
	gain := proceeds.Sub(acb)
	p.Units, _ = p.Units.Sub(x.Units)
	p.ACB = p.ACB.Sub(acb)
	s.appendRow(p, ledger.Row{
		Seq: it.entry.Seq, Date: it.date, Event: string(event.KindElectedTransfer),
		UnitsOut: x.Units, ACBDelta: money.Amount{}.Sub(acb), UnitsAfter: p.Units, ACBAfter: p.ACB,
		Disposition: &ledger.Disposition{Proceeds: proceeds, ACBAllocated: acb, GainLoss: gain, Allowed: gain},
		Status:      ledger.Final, Reasons: reasons,
		Note: strings.Join(append([]string{x.Attest}, notes...), "; "),
	})

	costs, err := consideration(proceeds, boot, x.Receive)
	if err != nil {
		return err
	}
	for i, r := range x.Receive {
		if s.provisional[poolKey{tp, x.Security}] { // the (c.1) floor read a provisional ACB
			s.provisional[poolKey{tp, r.Security}] = true
		}
		np := s.pool(tp, r.Security)
		np.Units, np.ACB = np.Units.Add(r.Units), np.ACB.Add(costs[i])
		s.appendRow(np, ledger.Row{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindElectedTransfer),
			UnitsIn: r.Units, ACBDelta: costs[i], UnitsAfter: np.Units, ACBAfter: np.ACB, Status: ledger.Final,
			Reasons: []cite.Code{cite.ClassCapital, cite.ElectedTransfer, cite.PoolAdd},
		})
	}
	return nil
}

// electedAmount applies 85(1)(c), (c.1), (b) and (e.3) to the elected
// amount e, returning the deemed amount and a note for each limit that
// changed it.
func electedAmount(e, fmv, cost, boot money.Amount) (money.Amount, []string) {
	ceiling := minAmount(e, fmv)                   // (c)
	floor := minAmount(fmv, cost)                  // (c.1)
	bootFloor := minAmount(boot, fmv)              // (b), subject to (c)
	deemed := maxAmount(ceiling, floor, bootFloor) // (e.3) where (c.1) and (b) both apply
	var notes []string
	if e.Cmp(fmv) > 0 {
		notes = append(notes, "85(1)(c): elected "+e.Cents()+" is above the FMV "+fmv.Cents())
	}
	raisedBy := func(f money.Amount) bool { return f.Cmp(ceiling) > 0 }
	switch {
	case raisedBy(floor) && raisedBy(bootFloor):
		notes = append(notes, "85(1)(c.1) floor "+floor.Cents()+" and 85(1)(b) boot floor "+bootFloor.Cents()+"; 85(1)(e.3) takes the greater")
	case raisedBy(floor):
		notes = append(notes, "85(1)(c.1): raised to the lesser of FMV and cost amount, "+floor.Cents())
	case raisedBy(bootFloor) && boot.Cmp(fmv) > 0:
		notes = append(notes, "85(1)(b) subject to (c): raised to the boot's FMV "+boot.Cents()+" but no higher than the FMV, "+bootFloor.Cents())
	case raisedBy(bootFloor):
		notes = append(notes, "85(1)(b): raised to the boot's FMV, "+bootFloor.Cents())
	}
	if len(notes) > 0 {
		notes = append(notes, "deemed elected amount "+deemed.Cents())
	}
	return deemed, notes
}

// consideration returns the cost of each received class under 85(1)(g)
// and (h), in order. The boot's own cost under (f) is min(boot, FMV); it
// is Canadian dollars and not tracked further.
func consideration(proceeds, boot money.Amount, receive []event.TransferReceived) ([]money.Amount, error) {
	var pref, common money.Amount
	for _, r := range receive {
		if r.Type == event.SharePreferred {
			pref = pref.Add(r.FMV)
		} else {
			common = common.Add(r.FMV)
		}
	}
	costs := make([]money.Amount, len(receive))
	forPref := maxAmount(proceeds.Sub(boot), money.Amount{}) // (g)
	var prefCost money.Amount
	for i, r := range receive {
		if r.Type != event.SharePreferred || r.FMV.IsZero() {
			continue
		}
		part, err := share(forPref, r.FMV, pref)
		if err != nil {
			return nil, err
		}
		costs[i] = minAmount(r.FMV, part)
		prefCost = prefCost.Add(costs[i])
	}
	forCommon := maxAmount(proceeds.Sub(boot).Sub(prefCost), money.Amount{}) // (h)
	for i, r := range receive {
		if r.Type != event.ShareCommon || r.FMV.IsZero() {
			continue
		}
		part, err := share(forCommon, r.FMV, common)
		if err != nil {
			return nil, err
		}
		costs[i] = part
	}
	return costs, nil
}

func minAmount(a, b money.Amount) money.Amount {
	if a.Cmp(b) < 0 {
		return a
	}
	return b
}

func maxAmount(as ...money.Amount) money.Amount {
	return slices.MaxFunc(as, func(a, b money.Amount) int { return a.Cmp(b) })
}
