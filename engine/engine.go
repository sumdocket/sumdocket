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
	"github.com/sumdocket/sumdocket/money"
	"github.com/sumdocket/sumdocket/rulepack"
)

// Compute returns the ledger for the active journal entries as of asOf.
// Entries are normally journal.Journal.Active(); their order does not
// matter.
func Compute(entries []journal.Entry, asOf date.Date) (*ledger.Result, error) {
	_, res, err := compute(entries, asOf)
	return res, err
}

// compute runs the pipeline and returns the final state with the result.
func compute(entries []journal.Entry, asOf date.Date) (*state, *ledger.Result, error) {
	s, err := newState(entries, asOf)
	if err != nil {
		return nil, nil, err
	}
	if err := s.classifyAll(); err != nil {
		return nil, nil, err
	}
	if err := s.recordMoves(); err != nil {
		return nil, nil, err
	}
	for _, it := range s.items {
		if err := s.apply(it); err != nil {
			return nil, nil, err
		}
		for _, a := range s.pending[it.entry.Seq] {
			s.addACB(it, a)
		}
	}
	res := s.result()
	if err := res.Validate(); err != nil {
		return nil, nil, err
	}
	return s, res, nil
}

// item is one dated event in processing order, with its rule pack.
type item struct {
	entry journal.Entry
	date  date.Date
	pack  rulepack.Pack
	pos   int // index in state.items
}

// context is what the undated events define. Security tickers live in
// state.tickers because ticker changes are dated.
type context struct {
	accountOwner    map[event.AccountID]event.TaxpayerID
	spouse          map[event.TaxpayerID]event.TaxpayerID
	classifications map[event.SecurityID][]classifyAt
	declarations    map[event.Seq]event.RegisteredRepurchaseDeclaration // by sale seq
	taxpayers       map[event.TaxpayerID]bool
	lossBalances    map[event.TaxpayerID][]lossBalanceAt
}

type lossBalanceAt struct {
	Seq event.Seq
	event.OpeningLossBalance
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
	traded   map[event.SecurityID]bool   // securities with any trade in the journal
	tickers  map[event.SecurityID]string // current ticker, updated in date order
	classOf  map[event.Seq]event.Classification
	moves    []move                       // units timeline (units.go)
	fraction map[event.Seq]money.Quantity // units disposed of by each fractional_cash
	pending  map[event.Seq][]addition     // 53(1)(f) additions, by the seq they follow
	claimed  map[event.Seq]event.Seq      // acquisition -> loss sale it counted toward
	pools    map[poolKey]*ledger.Pool
	excluded []ledger.Excluded
	// provisional marks pools whose later rows depend on a provisional
	// ACB addition (decision 0004).
	provisional map[poolKey]bool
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
			spouse:          map[event.TaxpayerID]event.TaxpayerID{},
			classifications: map[event.SecurityID][]classifyAt{},
			declarations:    map[event.Seq]event.RegisteredRepurchaseDeclaration{},
			taxpayers:       map[event.TaxpayerID]bool{},
			lossBalances:    map[event.TaxpayerID][]lossBalanceAt{},
		},
		traded:      map[event.SecurityID]bool{},
		tickers:     map[event.SecurityID]string{},
		classOf:     map[event.Seq]event.Classification{},
		fraction:    map[event.Seq]money.Quantity{},
		pending:     map[event.Seq][]addition{},
		claimed:     map[event.Seq]event.Seq{},
		pools:       map[poolKey]*ledger.Pool{},
		provisional: map[poolKey]bool{},
	}
	for _, e := range sorted {
		if err := notYetComputed(e); err != nil {
			return nil, err
		}
		if t, ok := tradeOf(e.Event); ok {
			s.traded[t.Security] = true
		}
		d, dated := tradeDate(e.Event)
		switch {
		case !dated:
			s.define(e)
		case d.After(asOf):
			// Not yet known at the as-of date (decision 0004).
		default:
			it := item{entry: e, date: d}
			if _, opening := e.Event.(event.OpeningPool); !opening { // carried in: no year's rules apply
				pack, err := rulepack.Select(d)
				if err != nil {
					return nil, err
				}
				it.pack = pack
			}
			s.items = append(s.items, it)
		}
	}
	// Trade date, then journal sequence (decision 0007). The sort is stable
	// and items are already in sequence order.
	slices.SortStableFunc(s.items, func(a, b item) int { return a.date.Compare(b.date) })
	for i := range s.items {
		s.items[i].pos = i
	}
	if err := s.checkClassifications(); err != nil {
		return nil, err
	}
	return s, nil
}

// notYetComputed refuses input the event file accepts but the engine does
// not compute yet: foreign-currency amounts until they are translated (slice
// D task D3), and foreign cash events until the cash pools exist (task D4).
// Without it, a USD amount would be computed as if it were CAD.
func notYetComputed(e journal.Entry) error {
	var currency string
	switch ev := e.Event.(type) {
	case event.Buy:
		currency = ev.Currency
	case event.Sell:
		currency = ev.Currency
	case event.ReturnOfCapital:
		currency = ev.Currency
	case event.ReinvestedDistribution:
		currency = ev.Currency
	case event.FractionalCash:
		currency = ev.Currency
	case event.FXConversion, event.ForeignCashReceipt, event.ForeignCashPayment,
		event.ForeignCashTransfer, event.OpeningForeignCash:
		return cite.ErrUnsupportedEvent.Newf("seq %d: %s is accepted in the event file but not yet computed (slice D task D4)", e.Seq, e.Event.Kind())
	}
	if currency != "" && currency != event.CAD {
		return cite.ErrNonCAD.Newf("seq %d: %s amounts are accepted in the event file but not yet translated (slice D task D3)", e.Seq, currency)
	}
	return nil
}

// apply runs the rules for one dated event, in rule order.
func (s *state) apply(it item) error {
	switch e := it.entry.Event.(type) {
	case event.Buy:
		if s.capital(it, e.Trade) {
			s.buy(it, e)
		}
	case event.Sell:
		if s.capital(it, e.Trade) {
			return s.sell(it, e)
		}
	case event.TickerChange:
		s.tickerChange(it, e)
	case event.ReturnOfCapital:
		return s.returnOfCapital(it, e)
	case event.ReinvestedDistribution:
		if s.capital(it, tradeView(e)) {
			s.reinvest(it, e)
		}
	case event.OpeningPool:
		return s.openingPool(it, e)
	case event.Split:
		return s.split(it, e)
	case event.FractionalCash:
		if s.capital(it, event.Trade{Account: e.Account, Security: e.Security}) {
			sl := event.Sell{
				Trade:    event.Trade{Account: e.Account, Security: e.Security, Quantity: s.fraction[it.entry.Seq], Currency: e.Currency},
				Proceeds: e.Proceeds,
			}
			return s.sell(it, sl)
		}
	}
	return nil
}

// tradeOf returns the trade fields of events that move units in an account:
// buys, sells and reinvested distributions.
func tradeOf(e event.Event) (event.Trade, bool) {
	switch e := e.(type) {
	case event.Buy:
		return e.Trade, true
	case event.Sell:
		return e.Trade, true
	case event.ReinvestedDistribution:
		return tradeView(e), true
	default:
		return event.Trade{}, false
	}
}

// tradeView presents a reinvested distribution as the acquisition it is,
// recognised on its record date (decision 0020). It has no per-event
// classification override.
func tradeView(r event.ReinvestedDistribution) event.Trade {
	return event.Trade{
		Account: r.Account, Security: r.Security, TradeDate: r.RecordDate, SettlementDate: r.RecordDate,
		Quantity: r.Units, Currency: r.Currency,
	}
}

// tradeDate returns the recognition date of a dated event: the trade date of
// a buy or sell (decision 0007), or the date of a ticker change.
func tradeDate(e event.Event) (date.Date, bool) {
	if t, ok := tradeOf(e); ok {
		return t.TradeDate, true
	}
	switch e := e.(type) {
	case event.TickerChange:
		return e.Date, true
	case event.ReturnOfCapital:
		return e.RecordDate, true // decision 0020
	case event.OpeningPool:
		return e.Date, true
	case event.Split:
		return e.Date, true
	case event.FractionalCash:
		return e.Date, true
	}
	return date.Date{}, false
}

// define records an undated event in the context. The journal has already
// checked references, so this cannot fail.
func (s *state) define(e journal.Entry) {
	switch ev := e.Event.(type) {
	case event.OpeningLossBalance:
		s.ctx.lossBalances[ev.Taxpayer] = append(s.ctx.lossBalances[ev.Taxpayer], lossBalanceAt{e.Seq, ev})
	case event.DefineTaxpayer:
		s.ctx.taxpayers[ev.ID] = true
		if ev.SpouseOf != "" {
			s.ctx.spouse[ev.ID] = ev.SpouseOf
			s.ctx.spouse[ev.SpouseOf] = ev.ID
		}
	case event.DefineAccount:
		s.ctx.accountOwner[ev.ID] = ev.Taxpayer
	case event.DefineSecurity:
		s.tickers[ev.ID] = ev.Ticker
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
