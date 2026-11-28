// Package engine computes the capital ledger as a pure function of journal
// entries, the rule packs and an explicit as-of date (decision 0004).
//
// Pipeline: sort entries by sequence; build the definition context
// (taxpayers, accounts, securities, classifications, declarations) from the
// undated events; take the dated events (buy, sell, ticker change) known at
// the as-of date, order them by trade date then sequence (decision 0007);
// select each event's rule pack by trade date (decision 0013); run the rule
// handlers; then the finalizers. Any error aborts with no partial result.
// The engine never reads the clock.
package engine

import (
	"sort"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
	"github.com/sumdocket/sumdocket/rulepack"
)

// Compute returns the ledger for the active journal entries as of asOf.
// Entries are normally journal.Journal.Active(); their order does not
// matter.
func Compute(entries []journal.Entry, asOf date.Date) (*ledger.Result, error) {
	return compute(defaultConfig(), entries, asOf)
}

// item is one dated event in processing order, with its rule pack.
type item struct {
	entry journal.Entry
	date  date.Date
	pack  rulepack.Pack
}

type handler func(*state, item) error

type config struct {
	selectPack func(date.Date) (rulepack.Pack, error)
	handlers   []handler
	finalizers []func(*state) error
	inspect    func(*state) // test hook, called after finalizers
}

// defaultConfig wires the shipped rule packs and the rule handlers. Rule
// handlers are added task by task (plan T10-T14).
func defaultConfig() config {
	return config{selectPack: rulepack.Select}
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

func compute(c config, entries []journal.Entry, asOf date.Date) (*ledger.Result, error) {
	if asOf.IsZero() {
		return nil, cite.ErrAsOfRequired.New("an explicit as-of date is required; the engine never reads the clock (decision 0004)")
	}
	sorted := append([]journal.Entry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Seq < sorted[j].Seq })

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
		if !dated {
			s.define(e)
			continue
		}
		if d.After(asOf) {
			continue // not yet known at the as-of date (decision 0004)
		}
		s.items = append(s.items, item{entry: e, date: d})
	}
	sort.SliceStable(s.items, func(i, j int) bool {
		if cmp := s.items[i].date.Compare(s.items[j].date); cmp != 0 {
			return cmp < 0
		}
		return s.items[i].entry.Seq < s.items[j].entry.Seq
	})

	for i := range s.items {
		p, err := c.selectPack(s.items[i].date)
		if err != nil {
			return nil, err
		}
		s.items[i].pack = p
	}
	for _, it := range s.items {
		for _, h := range c.handlers {
			if err := h(s, it); err != nil {
				return nil, err
			}
		}
	}
	for _, f := range c.finalizers {
		if err := f(s); err != nil {
			return nil, err
		}
	}
	if c.inspect != nil {
		c.inspect(s)
	}
	res := s.result()
	if err := res.Validate(); err != nil {
		return nil, err
	}
	return res, nil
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

// pool returns the pool for (taxpayer, security), creating it if needed.
func (s *state) pool(tp event.TaxpayerID, sec event.SecurityID) *ledger.Pool {
	k := poolKey{tp, sec}
	p, ok := s.pools[k]
	if !ok {
		p = &ledger.Pool{
			Taxpayer: tp, Security: sec, Ticker: s.ctx.securities[sec].Ticker,
			Units: money.Quantity{}, ACB: money.Amount{}, Rows: []ledger.Row{},
		}
		s.pools[k] = p
	}
	return p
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
	r.Sort()
	return r
}
