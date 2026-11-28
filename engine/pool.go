package engine

import (
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
)

// Rules 2 and 3: ACB and gain/loss on an identical-property pool.
//
// Rule 2 (ITA 54 "adjusted cost base", 53, 40(1); decision 0011): a buy's
// cost plus commission is added to ACB; a sale's gain is proceeds minus
// selling commission minus the ACB allocated to the units sold.
//
// Rule 3 (ITA 47(1)): every capital trade of the same taxpayer in the same
// security, in any taxable account, shares one pool at average cost. A sale
// allocates ACB × units sold / units held, leaving the average unchanged.

// pool returns the pool for (taxpayer, security), creating it if needed.
func (s *state) pool(tp event.TaxpayerID, sec event.SecurityID) *ledger.Pool {
	k := poolKey{tp, sec}
	p, ok := s.pools[k]
	if !ok {
		p = &ledger.Pool{Taxpayer: tp, Security: sec, Ticker: s.tickers[sec], Rows: []ledger.Row{}}
		s.pools[k] = p
	}
	return p
}

func (s *state) buy(it item, b event.Buy) {
	p := s.pool(s.ctx.accountOwner[b.Account], b.Security)
	cost := b.Cost.Add(b.Commission)
	p.Units = p.Units.Add(b.Quantity)
	p.ACB = p.ACB.Add(cost)
	s.appendRow(p, ledger.Row{
		Seq:        it.entry.Seq,
		Date:       it.date,
		Event:      string(event.KindBuy),
		UnitsIn:    b.Quantity,
		ACBDelta:   cost,
		UnitsAfter: p.Units,
		ACBAfter:   p.ACB,
		Status:     ledger.Final,
		Reasons:    []cite.Code{cite.ClassCapital, cite.ACBAcquisitionCost, cite.PoolAdd},
	})
}

func (s *state) sell(it item, sl event.Sell) error {
	p := s.pool(s.ctx.accountOwner[sl.Account], sl.Security)
	remaining, err := p.Units.Sub(sl.Quantity)
	if err != nil {
		return cite.ErrInsufficientUnits.Newf("seq %d: sells %s units of %s but taxpayer %s holds %s (decision 0010)",
			it.entry.Seq, sl.Quantity, sl.Security, p.Taxpayer, p.Units)
	}
	allocated, err := p.ACB.MulQuo(sl.Quantity, p.Units) // p.Units > 0 because Sub succeeded and Quantity > 0
	if err != nil {
		return err
	}
	gain := sl.Proceeds.Sub(sl.Commission).Sub(allocated)
	p.Units = remaining
	p.ACB = p.ACB.Sub(allocated)
	row := ledger.Row{
		Seq:        it.entry.Seq,
		Date:       it.date,
		Event:      string(event.KindSell),
		UnitsOut:   sl.Quantity,
		ACBDelta:   money.Amount{}.Sub(allocated),
		UnitsAfter: p.Units,
		ACBAfter:   p.ACB,
		Disposition: &ledger.Disposition{
			Proceeds:     sl.Proceeds,
			Outlays:      sl.Commission,
			ACBAllocated: allocated,
			GainLoss:     gain,
			Allowed:      gain, // rule 4 adjusts this for a superficial loss
		},
		Status:  ledger.Final,
		Reasons: []cite.Code{cite.ClassCapital, cite.GainDisposition, cite.PoolAllocate},
	}
	if gain.Sign() < 0 {
		if err := s.superficialLoss(it, sl, &row); err != nil {
			return err
		}
	}
	s.appendRow(p, row)
	return nil
}

// appendRow adds row to pool p. A pool that received a provisional ACB
// addition makes all its later rows provisional (decision 0004).
func (s *state) appendRow(p *ledger.Pool, row ledger.Row) {
	if s.provisional[poolKey{p.Taxpayer, p.Security}] {
		row.Status = ledger.Provisional
		if !slices.Contains(row.Reasons, cite.SLProvisional) {
			row.Reasons = append(row.Reasons, cite.SLProvisional)
		}
	}
	p.Rows = append(p.Rows, row)
}

// tickerChange records a new display ticker. Identity and pools are
// unchanged (decision 0006); every existing pool of the security gets an
// identity-only row.
func (s *state) tickerChange(it item, tc event.TickerChange) {
	s.tickers[tc.Security] = tc.NewTicker
	for k, p := range s.pools { // order is irrelevant: each pool gets its own row
		if k.security != tc.Security {
			continue
		}
		p.Ticker = tc.NewTicker
		s.appendRow(p, ledger.Row{
			Seq:        it.entry.Seq,
			Date:       it.date,
			Event:      string(event.KindTickerChange),
			UnitsAfter: p.Units,
			ACBAfter:   p.ACB,
			Status:     ledger.Final,
			Reasons:    []cite.Code{cite.IdentityTickerChange},
		})
	}
}
