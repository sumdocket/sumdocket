package engine

import (
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
)

// Rule 4: superficial loss (05 rule 4; ITA 54 "superficial loss",
// 40(2)(g)(i), 53(1)(f)).
//
// A capital loss is denied to the extent that the taxpayer or an affiliated
// person (here: a declared spouse, decision 0002) acquires identical property
// in the window from 30 days before to 30 days after the sale, inclusive, and
// holds it at the window's end:
//
//	denied = loss × min(units sold, units acquired in the window, units held at its end) / units sold
//
// following the average-loss method of archived CRA IT-456R para 12
// (decision 0003). The denied amount is added to the ACB of the units held
// at the window's end, split by holder (53(1)(f)), in a row dated on the
// later of the sale and the last qualifying acquisition (decision 0008).
// Units declared as bought in a registered plan count too, but their share
// is permanently denied (decision 0009). Overlapping sales and
// business-classified units are refused (decision 0018). A window still open
// at the as-of date makes the result provisional (decision 0004).

// move is a unit movement of a dated trade, recorded before the main pass so
// that a sale can look ahead to its window's end. Units never depend on ACB,
// so the lookahead is safe.
type move struct {
	pos  int // processing position in state.items
	seq  event.Seq
	date date.Date
	tp   event.TaxpayerID
	sec  event.SecurityID
	cls  event.Classification
	in   bool // units added (false: units removed)
	// acquire marks an acquisition for rule 4. An opening position adds
	// units without being an acquisition: its units were bought before the
	// journal starts (decision 0022).
	acquire bool
	qty     money.Quantity
}

// addition is a pending 53(1)(f) ACB addition, applied after the event at
// state.items[pos] is processed.
type addition struct {
	pool        poolKey
	sale        event.Seq
	amount      money.Amount
	provisional bool
}

// recordMoves lists the unit movements of all known trades, in processing
// order. It runs after classifyAll.
func (s *state) recordMoves() {
	for i, it := range s.items {
		if o, ok := it.entry.Event.(event.OpeningPool); ok {
			s.moves = append(s.moves, move{
				pos: i, seq: it.entry.Seq, date: it.date, tp: o.Taxpayer, sec: o.Security,
				cls: event.Capital, in: true, qty: o.Units,
			})
			continue
		}
		t, ok := tradeOf(it.entry.Event)
		if !ok {
			continue
		}
		_, isSell := it.entry.Event.(event.Sell)
		s.moves = append(s.moves, move{
			pos: i, seq: it.entry.Seq, date: it.date,
			tp: s.ctx.accountOwner[t.Account], sec: t.Security,
			cls: s.classOf[it.entry.Seq], in: !isSell, acquire: !isSell, qty: t.Quantity,
		})
	}
}

// window holds what a loss sale's superficial-loss window contains.
type window struct {
	held         map[event.TaxpayerID]money.Quantity // capital units held at the window's end
	acquired     money.Quantity                      // capital units acquired in the window
	acquisitions []event.Seq                         // the acquiring events
	last         int                                 // processing position of the last qualifying fact
}

// scan walks the group's movements in security sec up to the window's end.
// Only events known at the as-of date are in s.moves.
func (s *state) scan(sale item, sec event.SecurityID, group []event.TaxpayerID, start, end date.Date) (window, error) {
	w := window{held: map[event.TaxpayerID]money.Quantity{}, last: sale.pos}
	business := map[event.TaxpayerID]money.Quantity{}
	inWindow := func(d date.Date) bool { return !d.Before(start) && !d.After(end) }
	for _, m := range s.moves {
		if m.sec != sec || !slices.Contains(group, m.tp) || m.date.After(end) {
			continue
		}
		units := w.held
		if m.cls == event.Business {
			if m.acquire && inWindow(m.date) {
				return w, cite.ErrMixedClassification.Newf(
					"loss sale seq %d: seq %d acquires %s in the window as business (decision 0018)", sale.entry.Seq, m.seq, sec)
			}
			units = business
		}
		if m.in {
			units[m.tp] = units[m.tp].Add(m.qty)
		} else {
			left, err := units[m.tp].Sub(m.qty)
			if err != nil {
				return w, cite.ErrInsufficientUnits.Newf("seq %d sells more %s than taxpayer %s holds", m.seq, sec, m.tp)
			}
			units[m.tp] = left
		}
		if m.cls == event.Capital && m.acquire && inWindow(m.date) {
			w.acquired = w.acquired.Add(m.qty)
			w.acquisitions = append(w.acquisitions, m.seq)
			w.last = max(w.last, m.pos)
		}
	}
	for _, tp := range group {
		if !business[tp].IsZero() {
			return w, cite.ErrMixedClassification.Newf(
				"loss sale seq %d: taxpayer %s holds business-classified %s at the window's end (decision 0018)", sale.entry.Seq, tp, sec)
		}
	}
	return w, nil
}

// superficialLoss applies rule 4 to a capital sale at a loss, updating its
// row and scheduling the ACB additions.
func (s *state) superficialLoss(it item, sl event.Sell, row *ledger.Row) error {
	seq := it.entry.Seq
	decl, ok := s.ctx.declarations[seq]
	if !ok {
		return cite.ErrDeclarationMissing.Newf(
			"seq %d is a loss sale with no registered_repurchase_declaration (decision 0009)", seq)
	}
	seller := s.ctx.accountOwner[sl.Account]
	group := []event.TaxpayerID{seller}
	if spouse, ok := s.ctx.spouse[seller]; ok {
		group = append(group, spouse)
	}
	days := it.pack.SuperficialLossWindowDays
	end := it.date.AddDays(days)
	provisional := end.After(s.asOf)
	w, err := s.scan(it, sl.Security, group, it.date.AddDays(-days), end)
	if err != nil {
		return err
	}

	// Registered-plan units count as acquired and held (decision 0009).
	acquired := w.acquired.Add(decl.Quantity)
	heldAtEnd := decl.Quantity
	for _, tp := range group {
		heldAtEnd = heldAtEnd.Add(w.held[tp])
	}
	reacquired := money.MinQuantity(sl.Quantity, acquired, heldAtEnd)

	if !reacquired.IsZero() {
		for _, a := range w.acquisitions {
			if other, taken := s.claimed[a]; taken {
				return cite.ErrOverlappingWindows.Newf(
					"seq %d counts toward the superficial losses of both seq %d and seq %d (decision 0018)", a, other, seq)
			}
			s.claimed[a] = seq
		}
		loss := money.Amount{}.Sub(row.Disposition.GainLoss)
		denied, err := loss.MulQuo(reacquired, sl.Quantity)
		if err != nil {
			return err
		}
		row.Disposition.Denied = denied
		row.Disposition.Allowed = row.Disposition.GainLoss.Add(denied)
		row.Reasons = append(row.Reasons, cite.SLDenied)
		if reacquired.Cmp(sl.Quantity) < 0 {
			row.Reasons = append(row.Reasons, cite.SLPartial)
		}
		// Split the denial by units held at the window's end (decision 0003).
		after := s.items[w.last].entry.Seq
		for _, tp := range group {
			if w.held[tp].IsZero() {
				continue
			}
			share, err := denied.MulQuo(w.held[tp], heldAtEnd)
			if err != nil {
				return err
			}
			s.pending[after] = append(s.pending[after], addition{
				pool: poolKey{tp, sl.Security}, sale: seq, amount: share, provisional: provisional,
			})
		}
		if !decl.Quantity.IsZero() {
			permanent, err := denied.MulQuo(decl.Quantity, heldAtEnd)
			if err != nil {
				return err
			}
			row.Disposition.PermanentlyDenied = permanent
			row.Reasons = append(row.Reasons, cite.SLRegisteredPermanent)
		}
	}
	if provisional {
		row.Status = ledger.Provisional
		row.Reasons = append(row.Reasons, cite.SLProvisional)
	}
	return nil
}

// addACB applies a pending 53(1)(f) addition after the event it.
func (s *state) addACB(it item, a addition) {
	p := s.pool(a.pool.taxpayer, a.pool.security)
	p.ACB = p.ACB.Add(a.amount)
	row := ledger.Row{
		Seq:        a.sale,
		Date:       it.date,
		Event:      "superficial_loss_acb_add",
		ACBDelta:   a.amount,
		UnitsAfter: p.Units,
		ACBAfter:   p.ACB,
		Status:     ledger.Final,
		Reasons:    []cite.Code{cite.SLACBAdd},
	}
	if a.provisional {
		// Every later row of this pool depends on this addition.
		s.provisional[a.pool] = true
		row.Reasons = append(row.Reasons, cite.SLProvisional)
	}
	s.appendRow(p, row)
}
