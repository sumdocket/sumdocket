package engine

import (
	"cmp"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
)

// Rule 9: conversions, share exchanges and mergers (05 rule 9; decisions
// 0046, 0047).
//
// A reorganization replaces every unit of a security, for every holder, on
// its effective date. Each capital pool of the old security is emptied and
// its ACB becomes the cost of the shares received:
//
//   - 51(1): not a disposition (51(1)(c)); the cost carries (51(1)(d)).
//   - 85.1(1) and 85.1(5): deemed disposed of at ACB, so no gain; the
//     shares received cost that ACB (85.1(1)(a)).
//   - 87(4): likewise, the shares of the new corporation cost the ACB.
//
// With two or more classes received, the cost is split by their relative
// FMV immediately after the exchange, or by the issuer's percentages.

// corporateSecurities returns the securities a corporate action involves,
// for the classification-conflict check.
func corporateSecurities(e event.Event) []event.SecurityID {
	if r, ok := e.(event.Reorganization); ok {
		secs := []event.SecurityID{r.Security}
		for _, rc := range r.Receive {
			secs = append(secs, rc.Security)
		}
		return secs
	}
	return nil
}

// routeCode is the reason code of a rollover route.
func routeCode(r event.Route) cite.Code {
	switch r {
	case event.Route51:
		return cite.RolloverConversion
	case event.Route87:
		return cite.RolloverAmalgamation
	default: // 85.1, 85.1(5)
		return cite.RolloverShareExchange
	}
}

// weights returns each received class's share weight: the issuer's
// percentage, or units per old unit times FMV per unit, or 1 for a single
// class given without FMV.
func weights(receive []event.Received) []money.Amount {
	w := make([]money.Amount, len(receive))
	for i, r := range receive {
		switch {
		case r.Percent != nil:
			w[i] = *r.Percent
		case r.FMVPerUnit != nil:
			w[i] = r.FMVPerUnit.Mul(r.UnitsPerOld)
		default:
			w[i] = hundred
		}
	}
	return w
}

var hundred, _ = money.ParseAmount("100")

// share returns a × part / whole, for non-negative amounts with whole > 0.
func share(a, part, whole money.Amount) (money.Amount, error) {
	p, err := money.QuantityOf(part)
	if err != nil {
		return money.Amount{}, err
	}
	w, err := money.QuantityOf(whole)
	if err != nil {
		return money.Amount{}, err
	}
	return a.MulQuo(p, w)
}

// poolsOf returns the keys of the pools of sec holding units, in a fixed
// order.
func (s *state) poolsOf(sec event.SecurityID) []poolKey {
	var keys []poolKey
	for k, p := range s.pools {
		if k.security == sec && !p.Units.IsZero() {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, func(a, b poolKey) int { return cmp.Compare(a.taxpayer, b.taxpayer) })
	return keys
}

func (s *state) reorganization(it item, r event.Reorganization) error {
	if s.ctx.isBusiness(r.Security) {
		s.excluded = append(s.excluded, ledger.Excluded{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindReorganization),
			Security: r.Security, Reasons: []cite.Code{cite.ClassBusinessExcluded},
		})
	}
	codes := []cite.Code{cite.ClassCapital, routeCode(r.Route)}
	if len(r.Receive) > 1 {
		codes = append(codes, cite.RolloverFMVAllocation)
	}
	w := weights(r.Receive)
	var total money.Amount
	for _, x := range w {
		total = total.Add(x)
	}
	for _, k := range s.poolsOf(r.Security) {
		p := s.pools[k]
		units, acb := p.Units, p.ACB
		p.Units, p.ACB = money.Quantity{}, money.Amount{}
		row := ledger.Row{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindReorganization),
			UnitsOut: units, ACBDelta: money.Amount{}.Sub(acb), Status: ledger.Final,
			Reasons: slices.Clone(codes), Note: r.Attest,
		}
		if r.Route != event.Route51 { // 51(1)(c): not a disposition
			row.Disposition = &ledger.Disposition{Proceeds: acb, ACBAllocated: acb}
		}
		s.appendRow(p, row)
		for i, rc := range r.Receive {
			n, err := units.MulQuo(rc.UnitsPerOld, one)
			if err != nil {
				return err
			}
			cost, err := share(acb, w[i], total)
			if err != nil {
				return err
			}
			if s.provisional[k] { // the cost depends on a provisional addition
				s.provisional[poolKey{k.taxpayer, rc.Security}] = true
			}
			np := s.pool(k.taxpayer, rc.Security)
			np.Units, np.ACB = np.Units.Add(n), np.ACB.Add(cost)
			s.appendRow(np, ledger.Row{
				Seq: it.entry.Seq, Date: it.date, Event: string(event.KindReorganization),
				UnitsIn: n, ACBDelta: cost, UnitsAfter: np.Units, ACBAfter: np.ACB, Status: ledger.Final,
				Reasons: append(slices.Clone(codes), cite.PoolAdd),
			})
		}
	}
	return nil
}
