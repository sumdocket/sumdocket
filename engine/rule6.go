package engine

import (
	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
)

// Rule 6: return of capital (05 rule 6; ITA 53(2)(h)(i.1), 53(2)(a)(ii),
// 40(3), 53(1)(a); decision 0020).
//
// A return of capital is entered per unit. Each capital pool holding the
// security on the record date has its ACB reduced by per unit × units held.
// ACB never goes below zero: an excess is an immediate capital gain and is
// not carried. A negative amount (negative T3 box 42) increases ACB.
//
// "Units held on the record date" means units held after every earlier
// event in processing order. Events on the same date run in sequence order
// (decision 0007; only arrivals of foreign cash come first, decision 0050),
// so a buy entered before the return of capital on its record date counts
// as held, and a buy entered after it does not.

func (s *state) returnOfCapital(it item, roc event.ReturnOfCapital) error {
	if s.ctx.isBusiness(roc.Security) {
		s.excluded = append(s.excluded, ledger.Excluded{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindReturnOfCapital),
			Security: roc.Security, Reasons: []cite.Code{cite.ClassBusinessExcluded},
		})
		return nil
	}
	held := false
	for k, p := range s.pools { // order is irrelevant: each pool gets its own row
		if k.security != roc.Security || p.Units.IsZero() {
			continue
		}
		held = true
		foreign := roc.PerUnit.Mul(p.Units)
		total := foreign
		tr, err := s.translate(it, roc.Currency, roc.PaymentDate, &total) // decision 0033
		if err != nil {
			return err
		}
		if tr != nil && foreign.Sign() > 0 { // the cash paid out is foreign currency acquired
			if err := s.acquireCash(it, k.taxpayer, roc.Currency, foreign, total, tr, ""); err != nil {
				return err
			}
		}
		row := ledger.Row{Seq: it.entry.Seq, Date: it.date, Event: string(event.KindReturnOfCapital), FX: tr, Status: ledger.Final}
		switch {
		case total.Sign() < 0:
			row.ACBDelta = money.Amount{}.Sub(total)
			row.Reasons = []cite.Code{cite.ROCNegativeIncrease}
		case total.Cmp(p.ACB) <= 0:
			row.ACBDelta = money.Amount{}.Sub(total)
			row.Reasons = []cite.Code{cite.ROCReduce}
		default:
			excess := total.Sub(p.ACB)
			row.ACBDelta = money.Amount{}.Sub(p.ACB)
			row.Disposition = &ledger.Disposition{GainLoss: excess, Allowed: excess}
			row.Reasons = []cite.Code{cite.ROCReduce, cite.ROCExcessGain}
		}
		if tr != nil {
			row.Reasons = append(row.Reasons, append(fxReasons(tr), cite.FXROCDateLimitation)...)
		}
		p.ACB = p.ACB.Add(row.ACBDelta)
		row.UnitsAfter, row.ACBAfter = p.Units, p.ACB
		rk := rocKey{k, it.date.Year()}
		s.rocApplied[rk] = s.rocApplied[rk].Add(total)
		s.appendRow(p, row)
	}
	if !held {
		return cite.ErrNoHolding.Newf("seq %d: return of capital on %s, but no taxpayer holds units on the record date %s (decision 0020)",
			it.entry.Seq, roc.Security, it.date)
	}
	return nil
}
