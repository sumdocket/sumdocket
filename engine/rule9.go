package engine

import (
	"cmp"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/fx"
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
//   - taxable, or 85.1 for a taxpayer who elected out: a disposition at the
//     FMV of everything received, which then costs its FMV; a loss goes
//     through rule 4 (decision 0047 points 2 and 4).
//   - 86(1): the boot costs its FMV (86(1)(a)); the shares cost the ACB less
//     the boot, not below zero (86(1)(b)); proceeds are their cost plus the
//     boot (86(1)(c)), so the gain is the boot in excess of the ACB.
//
// Foreign boot is translated on the effective date and acquires foreign
// cash, as a foreign return of capital does (decisions 0033, 0034).
//
// With two or more classes received, the cost is split by their relative
// FMV immediately after the exchange, or by the issuer's percentages.

// corporateSecurities returns the securities a corporate action involves,
// for the classification-conflict check.
// The security given up comes first.
func corporateSecurities(e event.Event) []event.SecurityID {
	switch e := e.(type) {
	case event.Reorganization:
		secs := []event.SecurityID{e.Security}
		for _, r := range e.Receive {
			secs = append(secs, r.Security)
		}
		return secs
	case event.ElectedTransfer:
		secs := []event.SecurityID{e.Security}
		for _, r := range e.Receive {
			secs = append(secs, r.Security)
		}
		return secs
	case event.SpinOff:
		return []event.SecurityID{e.Security, e.Receive.Security}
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
	case event.Route86:
		return cite.RolloverReorganization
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
	var losers []event.TaxpayerID
	for _, k := range s.poolsOf(r.Security) {
		_, electedOut := s.ctx.elections[election{it.entry.Seq, k.taxpayer}]
		if r.Route == event.RouteTaxable || electedOut {
			loss, err := s.taxableExchange(it, r, k, losers)
			if err != nil {
				return err
			}
			if loss {
				losers = append(losers, k.taxpayer)
			}
			continue
		}
		p := s.pools[k]
		units, acb := p.Units, p.ACB
		var boot money.Amount
		var tr *fx.Translation
		if r.BootPerOld != nil {
			foreign := r.BootPerOld.Mul(units)
			boot = foreign
			var err error
			if tr, err = s.translate(it, r.Currency, r.Date, &boot); err != nil {
				return err
			}
			if tr != nil {
				if err := s.acquireCash(it, k.taxpayer, r.Currency, foreign, boot, tr, ""); err != nil {
					return err
				}
			}
		}
		cost := acb.Sub(boot) // 86(1)(b)
		if cost.Sign() < 0 {
			cost = money.Amount{}
		}
		p.Units, p.ACB = money.Quantity{}, money.Amount{}
		row := ledger.Row{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindReorganization),
			UnitsOut: units, ACBDelta: money.Amount{}.Sub(acb), FX: tr, Status: ledger.Final,
			Reasons: append(slices.Clone(codes), fxReasons(tr)...), Note: r.Attest,
		}
		if r.Route != event.Route51 { // 51(1)(c): not a disposition
			proceeds := cost.Add(boot) // 86(1)(c); ACB itself on the other routes
			gain := proceeds.Sub(acb)
			row.Disposition = &ledger.Disposition{Proceeds: proceeds, ACBAllocated: acb, GainLoss: gain, Allowed: gain}
		}
		s.appendRow(p, row)
		for i, rc := range r.Receive {
			n, err := units.MulQuo(rc.UnitsPerOld, one)
			if err != nil {
				return err
			}
			part, err := share(cost, w[i], total)
			if err != nil {
				return err
			}
			if s.provisional[k] { // the cost depends on a provisional addition
				s.provisional[poolKey{k.taxpayer, rc.Security}] = true
			}
			np := s.pool(k.taxpayer, rc.Security)
			np.Units, np.ACB = np.Units.Add(n), np.ACB.Add(part)
			s.appendRow(np, ledger.Row{
				Seq: it.entry.Seq, Date: it.date, Event: string(event.KindReorganization),
				UnitsIn: n, ACBDelta: part, UnitsAfter: np.Units, ACBAfter: np.ACB, Status: ledger.Final,
				Reasons: append(slices.Clone(codes), cite.PoolAdd),
			})
		}
	}
	return nil
}

// taxableExchange disposes of pool k at the FMV of everything received,
// in CAD on the effective date, and gives each received class its FMV as
// cost. It reports whether the disposition is a loss. losers are the
// taxpayers with an earlier loss on the same exchange. They share its one
// declaration, which can only say "0": registered units are replaced by
// the exchange too, which rule 4's substituted-property test refuses.
func (s *state) taxableExchange(it item, r event.Reorganization, k poolKey, losers []event.TaxpayerID) (bool, error) {
	code, note := cite.ExchangeTaxable, r.Attest
	if r.Route != event.RouteTaxable {
		code, note = cite.ExchangeElectionOut, r.Attest+"; election: "+s.ctx.elections[election{it.entry.Seq, k.taxpayer}]
	}
	p := s.pools[k]
	units, acb := p.Units, p.ACB
	costs := make([]money.Amount, len(r.Receive))
	amounts := make([]*money.Amount, 0, len(r.Receive)+1)
	for i, rc := range r.Receive {
		if rc.FMVPerUnit == nil {
			return false, cite.ErrFMVRequired.Newf("seq %d: taxpayer %s elected out of 85.1, so %s costs its FMV, which the event does not give (decision 0046)",
				it.entry.Seq, k.taxpayer, rc.Security)
		}
		n, err := units.MulQuo(rc.UnitsPerOld, one)
		if err != nil {
			return false, err
		}
		costs[i] = rc.FMVPerUnit.Mul(n)
		amounts = append(amounts, &costs[i])
	}
	var boot, foreignBoot money.Amount
	if r.BootPerOld != nil {
		foreignBoot = r.BootPerOld.Mul(units)
		boot = foreignBoot
		amounts = append(amounts, &boot)
	}
	tr, err := s.translate(it, r.Currency, r.Date, amounts...)
	if err != nil {
		return false, err
	}
	if tr != nil && r.BootPerOld != nil {
		if err := s.acquireCash(it, k.taxpayer, r.Currency, foreignBoot, boot, tr, ""); err != nil {
			return false, err
		}
	}
	proceeds := boot
	for _, c := range costs {
		proceeds = proceeds.Add(c)
	}
	gain := proceeds.Sub(acb)
	p.Units, p.ACB = money.Quantity{}, money.Amount{}
	row := ledger.Row{
		Seq: it.entry.Seq, Date: it.date, Event: string(event.KindReorganization),
		UnitsOut: units, ACBDelta: money.Amount{}.Sub(acb), FX: tr, Status: ledger.Final,
		Disposition: &ledger.Disposition{Proceeds: proceeds, ACBAllocated: acb, GainLoss: gain, Allowed: gain},
		Reasons:     append([]cite.Code{cite.ClassCapital, code}, fxReasons(tr)...), Note: note,
	}
	loss := gain.Sign() < 0
	if loss {
		for _, other := range losers {
			if s.ctx.spouse[other] == k.taxpayer {
				return false, cite.ErrOverlappingWindows.Newf("seq %d: spouses %s and %s both realize a loss on it, and their superficial-loss windows would overlap (decision 0047)",
					it.entry.Seq, other, k.taxpayer)
			}
		}
		if err := s.superficialLoss(it, k.taxpayer, r.Security, units, &row); err != nil {
			return false, err
		}
	}
	s.appendRow(p, row)
	for i, rc := range r.Receive {
		n, _ := units.MulQuo(rc.UnitsPerOld, one) // computed above without error
		np := s.pool(k.taxpayer, rc.Security)
		np.Units, np.ACB = np.Units.Add(n), np.ACB.Add(costs[i])
		s.appendRow(np, ledger.Row{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindReorganization),
			UnitsIn: n, ACBDelta: costs[i], UnitsAfter: np.Units, ACBAfter: np.ACB, FX: tr, Status: ledger.Final,
			Reasons: append(append([]cite.Code{cite.ClassCapital, code}, fxReasons(tr)...), cite.PoolAdd),
		})
	}
	return loss, nil
}
