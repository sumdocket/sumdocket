package engine

import (
	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
)

// Rule 10: spin-offs (05 rule 10; ITA 86.1, 52(2); decision 0049).
//
// Every holder of the original shares receives the spin-off shares. For a
// taxpayer who made the 86.1 election, the original ACB A is reduced by
// A × B / C, B being the spin-off shares' FMV and C that plus the original
// shares' FMV, both immediately after the distribution; the spin-off shares
// cost the reduction. FMVs are only a ratio here. Without the election
// 52(2) applies: the spin-off shares cost their FMV (translated on the
// distribution date), the original ACB is unchanged, and the FMV is a
// dividend in kind listed in the year summary.

func (s *state) spinOff(it item, so event.SpinOff) error {
	if s.ctx.isBusiness(so.Security) {
		s.excluded = append(s.excluded, ledger.Excluded{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindSpinOff),
			Security: so.Security, Reasons: []cite.Code{cite.ClassBusinessExcluded},
		})
	}
	spun := so.Receive.FMVPerUnit.Mul(so.Receive.UnitsPerOld) // B per original share
	all := so.OriginalFMVPerUnit.Add(spun)                    // C per original share
	for _, k := range s.poolsOf(so.Security) {
		p := s.pools[k]
		n, err := p.Units.MulQuo(so.Receive.UnitsPerOld, one)
		if err != nil {
			return err
		}
		var cost money.Amount
		var tr *fx.Translation
		code := cite.SpinOffNotElected
		if attest, elected := s.ctx.elections[election{it.entry.Seq, k.taxpayer}]; elected {
			code = cite.SpinOffElected
			if cost, err = share(p.ACB, spun, all); err != nil {
				return err
			}
			p.ACB = p.ACB.Sub(cost)
			s.appendRow(p, ledger.Row{
				Seq: it.entry.Seq, Date: it.date, Event: string(event.KindSpinOff),
				ACBDelta: money.Amount{}.Sub(cost), UnitsAfter: p.Units, ACBAfter: p.ACB, Status: ledger.Final,
				Reasons: []cite.Code{cite.ClassCapital, code}, Note: so.Attest + "; election: " + attest,
			})
		} else {
			cost = so.Receive.FMVPerUnit.Mul(n)
			if tr, err = s.translate(it, so.Currency, so.Date, &cost); err != nil {
				return err
			}
			s.dividends[k.taxpayer] = append(s.dividends[k.taxpayer], ledger.DividendInKind{
				Seq: it.entry.Seq, Date: it.date, Security: so.Receive.Security, Amount: cost,
				Reasons: append([]cite.Code{code}, fxReasons(tr)...),
			})
		}
		if s.provisional[k] && code == cite.SpinOffElected { // the cost is a share of a provisional ACB
			s.provisional[poolKey{k.taxpayer, so.Receive.Security}] = true
		}
		np := s.pool(k.taxpayer, so.Receive.Security)
		np.Units, np.ACB = np.Units.Add(n), np.ACB.Add(cost)
		row := ledger.Row{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindSpinOff),
			UnitsIn: n, ACBDelta: cost, UnitsAfter: np.Units, ACBAfter: np.ACB, FX: tr, Status: ledger.Final,
			Reasons: append(append([]cite.Code{cite.ClassCapital, code}, fxReasons(tr)...), cite.PoolAdd),
		}
		if code == cite.SpinOffNotElected {
			row.Note = so.Attest
		}
		s.appendRow(np, row)
	}
	return nil
}
