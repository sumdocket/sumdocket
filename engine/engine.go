// Package engine computes the capital ledger as a pure function of journal
// entries, the rule packs and an explicit as-of date (decision 0004).
//
// Pipeline: sort entries by sequence; build the definition context
// (taxpayers, accounts, securities, classifications, declarations) from the
// undated events; take the dated events (buy, sell, ticker change) known at
// the as-of date, order them by trade date then sequence (decision 0007);
// select each event's rule pack by trade date (decision 0013); apply the
// rules. Any error aborts with no partial result. The engine never reads the
// clock.
package engine

import (
	"cmp"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/rulepack"
)

// Compute returns the ledger for the active journal entries as of asOf.
// Entries are normally journal.Journal.Active(); their order does not
// matter.
func Compute(entries []journal.Entry, asOf date.Date) (*ledger.Result, error) {
	s, err := newState(entries, asOf)
	if err != nil {
		return nil, err
	}
	// Rules 1-4 are applied here as they are implemented (plan T10-T14).
	res := s.result()
	if err := res.Validate(); err != nil {
		return nil, err
	}
	return res, nil
}

// item is one dated event in processing order, with its rule pack.
type item struct {
	entry journal.Entry
	date  date.Date
	pack  rulepack.Pack
}

// context is everything the undated events define.
type context struct {
	accountOwner    map[event.AccountID]event.TaxpayerID
	securities      map[event.SecurityID]event.DefineSecurity
	spouse          map[event.TaxpayerID]event.TaxpayerID
	classifications map[event.SecurityID][]classifyAt
	declarations    map[event.Seq]event.RegisteredRepurchaseDeclaration // by sale seq
}

type classifyAt struct {
	Seq            event.Seq
	Classification event.Classification
}

type poolKey struct {
	taxpayer event.TaxpayerID
	security event.SecurityID
}

// state is the engine's working state for one computation.
type state struct {
	asOf     date.Date
	ctx      context
	items    []item
	pools    map[poolKey]*ledger.Pool
	excluded []ledger.Excluded
}

// newState builds the definition context and the ordered, pack-tagged list
// of dated events known at asOf.
func newState(entries []journal.Entry, asOf date.Date) (*state, error) {
	if asOf.IsZero() {
		return nil, cite.ErrAsOfRequired.New("an explicit as-of date is required; the engine never reads the clock (decision 0004)")
	}
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, func(a, b journal.Entry) int { return cmp.Compare(a.Seq, b.Seq) })

	s := &state{
		asOf: asOf,
		ctx: context{
			accountOwner:    map[event.AccountID]event.TaxpayerID{},
			securities:      map[event.SecurityID]event.DefineSecurity{},
			spouse:          map[event.TaxpayerID]event.TaxpayerID{},
			classifications: map[event.SecurityID][]classifyAt{},
			declarations:    map[event.Seq]event.RegisteredRepurchaseDeclaration{},
		},
		pools: map[poolKey]*ledger.Pool{},
	}
	for _, e := range sorted {
		d, dated := tradeDate(e.Event)
		switch {
		case !dated:
			s.define(e)
		case d.After(asOf):
			// Not yet known at the as-of date (decision 0004).
		default:
			pack, err := rulepack.Select(d)
			if err != nil {
				return nil, err
			}
			s.items = append(s.items, item{entry: e, date: d, pack: pack})
		}
	}
	// Trade date, then journal sequence (decision 0007). The sort is stable
	// and items are already in sequence order.
	slices.SortStableFunc(s.items, func(a, b item) int { return a.date.Compare(b.date) })
	return s, nil
}

// tradeDate returns the recognition date of dated events (decision 0007).
func tradeDate(e event.Event) (date.Date, bool) {
	switch e := e.(type) {
	case event.Buy:
		return e.TradeDate, true
	case event.Sell:
		return e.TradeDate, true
	case event.TickerChange:
		return e.Date, true
	default:
		return date.Date{}, false
	}
}

// define records an undated event in the context. The journal has already
// checked references, so this cannot fail.
func (s *state) define(e journal.Entry) {
	switch ev := e.Event.(type) {
	case event.DefineTaxpayer:
		if ev.SpouseOf != "" {
			s.ctx.spouse[ev.ID] = ev.SpouseOf
			s.ctx.spouse[ev.SpouseOf] = ev.ID
		}
	case event.DefineAccount:
		s.ctx.accountOwner[ev.ID] = ev.Taxpayer
	case event.DefineSecurity:
		s.ctx.securities[ev.ID] = ev
	case event.Classify:
		s.ctx.classifications[ev.Security] = append(s.ctx.classifications[ev.Security], classifyAt{e.Seq, ev.Classification})
	case event.RegisteredRepurchaseDeclaration:
		s.ctx.declarations[ev.Sale] = ev
	}
}

func (s *state) result() *ledger.Result {
	r := &ledger.Result{AsOf: s.asOf, Pools: []ledger.Pool{}, Excluded: append([]ledger.Excluded{}, s.excluded...)}
	for _, p := range s.pools {
		r.Pools = append(r.Pools, *p)
		for _, row := range p.Rows {
			if row.Status == ledger.Provisional {
				r.Provisional = true
			}
		}
	}
	slices.SortFunc(r.Pools, func(a, b ledger.Pool) int {
		return cmp.Or(cmp.Compare(a.Taxpayer, b.Taxpayer), cmp.Compare(a.Security, b.Security))
	})
	slices.SortFunc(r.Excluded, func(a, b ledger.Excluded) int { return cmp.Compare(a.Seq, b.Seq) })
	return r
}
