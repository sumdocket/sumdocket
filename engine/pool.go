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

func (s *state) buy(it item, b event.Buy) error {
	foreign := b.Cost.Add(b.Commission)
	cost := foreign
	tr, err := s.translate(it, b.Currency, it.date, &cost)
	if err != nil {
		return err
	}
	tp := s.ctx.accountOwner[b.Account]
	if tr != nil { // paying in foreign cash disposes of it (05 rule 11)
		if err := s.disposeCash(it, tp, b.Currency, foreign, cost, tr, ""); err != nil {
			return err
		}
	}
	p := s.pool(tp, b.Security)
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
		FX:         tr,
		Status:     ledger.Final,
		Reasons: slices.Concat([]cite.Code{cite.ClassCapital, cite.ACBAcquisitionCost, cite.PoolAdd},
			fxReasons(tr), s.integratedReasons(it, b.Currency, b.Security)),
	})
	return nil
}

func (s *state) sell(it item, sl event.Sell) error {
	// From here on the sale's amounts are in CAD, including for rule 4.
	foreignNet := sl.Proceeds.Sub(sl.Commission)
	tr, err := s.translate(it, sl.Currency, it.date, &sl.Proceeds, &sl.Commission)
	if err != nil {
		return err
	}
	tp := s.ctx.accountOwner[sl.Account]
	if err := s.saleCash(it, tp, sl.Currency, foreignNet, sl.Proceeds.Sub(sl.Commission), tr); err != nil {
		return err
	}
	p := s.pool(tp, sl.Security)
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
		Event:      string(it.entry.Event.Kind()), // sell, or fractional_cash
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
		FX:     tr,
		Status: ledger.Final,
		Reasons: slices.Concat([]cite.Code{cite.ClassCapital, cite.GainDisposition, cite.PoolAllocate},
			fxReasons(tr), s.integratedReasons(it, sl.Currency, sl.Security)),
	}
	if gain.Sign() < 0 {
		if err := s.superficialLoss(it, tp, sl.Security, sl.Quantity, &row); err != nil {
			return err
		}
	}
	if _, ok := it.entry.Event.(event.FractionalCash); ok {
		row.Reasons = append(row.Reasons, cite.FractionDisposed) // decision 0021
	}
	s.appendRow(p, row)
	return nil
}

// split replaces every unit of the security in proportion; total ACB is
// unchanged (05 rule 8; CRA IT-65).
func (s *state) split(it item, sp event.Split) error {
	for k, p := range s.pools { // order is irrelevant: each pool gets its own row
		if k.security != sp.Security || p.Units.IsZero() {
			continue
		}
		before := p.Units
		after, err := before.MulQuo(sp.New, sp.Old)
		if err != nil {
			return err
		}
		row := ledger.Row{Seq: it.entry.Seq, Date: it.date, Event: string(event.KindSplit), Status: ledger.Final,
			Reasons: []cite.Code{cite.SplitUnits}}
		added, change, err := unitsChange(before, after)
		if err != nil {
			return err
		}
		if added {
			row.UnitsIn = change
		} else {
			row.UnitsOut = change
		}
		p.Units = after
		row.UnitsAfter, row.ACBAfter = p.Units, p.ACB
		s.appendRow(p, row)
	}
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

// reinvest adds a reinvested distribution's actual cost and units (05 rule
// 7; decision 0020).
func (s *state) reinvest(it item, r event.ReinvestedDistribution) error {
	amount := r.Amount
	tr, err := s.translate(it, r.Currency, r.PaymentDate, &amount) // decision 0033
	if err != nil {
		return err
	}
	p := s.pool(s.ctx.accountOwner[r.Account], r.Security)
	p.Units = p.Units.Add(r.Units)
	p.ACB = p.ACB.Add(amount)
	s.appendRow(p, ledger.Row{
		Seq:        it.entry.Seq,
		Date:       it.date,
		Event:      string(event.KindReinvestedDistribution),
		UnitsIn:    r.Units,
		ACBDelta:   amount,
		UnitsAfter: p.Units,
		ACBAfter:   p.ACB,
		FX:         tr,
		Status:     ledger.Final,
		Reasons:    append([]cite.Code{cite.ClassCapital, cite.DistReinvested, cite.PoolAdd}, fxReasons(tr)...),
	})
	return nil
}

// openingPool carries in a position held before the journal starts, with
// its attestation as the row's note (decision 0022). Openings come before
// any other activity in the pool; there may be one per account. classifyAll
// has already refused an unclassified security.
func (s *state) openingPool(it item, o event.OpeningPool) error {
	if s.classOf[it.entry.Seq] == event.Business {
		s.excluded = append(s.excluded, ledger.Excluded{
			Seq: it.entry.Seq, Date: it.date, Event: string(event.KindOpeningPool),
			Taxpayer: o.Taxpayer, Security: o.Security, Reasons: []cite.Code{cite.ClassBusinessExcluded},
		})
		return nil
	}
	if p, exists := s.pools[poolKey{o.Taxpayer, o.Security}]; exists && !onlyOpenings(p.Rows, event.KindOpeningPool) {
		return cite.ErrOpeningNotFirst.Newf("seq %d: opening position for %s in %s comes after other activity in that pool",
			it.entry.Seq, o.Taxpayer, o.Security)
	}
	p := s.pool(o.Taxpayer, o.Security)
	p.Units, p.ACB = p.Units.Add(o.Units), p.ACB.Add(o.ACB)
	s.appendRow(p, ledger.Row{
		Seq:        it.entry.Seq,
		Date:       it.date,
		Event:      string(event.KindOpeningPool),
		UnitsIn:    o.Units,
		ACBDelta:   o.ACB,
		UnitsAfter: p.Units,
		ACBAfter:   p.ACB,
		Status:     ledger.Final,
		Reasons:    []cite.Code{cite.ClassCapital, cite.ACBOpeningAttested},
		Note:       o.Attestation,
	})
	return nil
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
