// Package engine computes the capital ledger as a pure function of journal
// entries, the rule packs, an explicit as-of date (decision 0004) and the
// Bank of Canada rates files given (decision 0031).
//
// Pipeline: sort entries by sequence; build the definition context
// (taxpayers, accounts, securities, classifications, declarations) from the
// undated events; take the dated events (buy, sell, ticker change) known at
// the as-of date, order them by trade date then sequence (decision 0007),
// arrivals of foreign cash first on their date (decision 0050);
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
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
	"github.com/sumdocket/sumdocket/rulepack"
)

// Compute returns the ledger for the active journal entries as of asOf,
// translating foreign amounts with rates. Entries are normally
// journal.Journal.Active(); their order does not matter. rates may be nil
// when every amount is in CAD.
func Compute(entries []journal.Entry, asOf date.Date, rates *fx.Table) (*ledger.Result, error) {
	_, res, err := compute(entries, asOf, rates)
	return res, err
}

// compute runs the pipeline and returns the final state with the result.
func compute(entries []journal.Entry, asOf date.Date, rates *fx.Table) (*state, *ledger.Result, error) {
	s, err := newState(entries, asOf)
	if err != nil {
		return nil, nil, err
	}
	s.rates = rates
	if err := s.classifyAll(); err != nil {
		return nil, nil, err
	}
	if err := s.recordMoves(); err != nil {
		return nil, nil, err
	}
	positions := s.newTradePositions()
	for _, it := range s.items {
		if err := s.apply(it); err != nil {
			return nil, nil, err
		}
		for _, a := range s.pending[it.entry.Seq] {
			s.addACB(it, a)
		}
		var k accountKey
		var wasHeld, isTrade bool
		if positions != nil {
			var tr event.Trade
			tr, isTrade = tradeOf(it.entry.Event)
			if isTrade {
				k = accountKey{s.ctx.accountOwner[tr.Account], tr.Account, tr.Security}
				wasHeld = !s.held.units[k].IsZero()
			}
		}
		if err := s.trackHoldings(it); err != nil {
			return nil, nil, err
		}
		if positions != nil {
			positions.snapshot(s, it, k, wasHeld, isTrade)
		} else if err := s.snapshotT1135(it); err != nil {
			return nil, nil, err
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
	// T1135 attestations (decision 0030). A security missing from
	// foreignProperty has not been attested either way.
	foreignProperty  map[event.SecurityID]bool
	securityCurrency map[event.SecurityID]string
	location         map[event.AccountID]event.AccountLocation
	t3Slips          []t3SlipAt // in journal order (decision 0045)
	// elections are the taxpayers' spin-off and election-out elections, by
	// the event they refer to, with their attestations (decisions 0047,
	// 0049).
	elections map[election]string
}

// election is a taxpayer's election on the corporate action at seq.
type election struct {
	seq event.Seq
	tp  event.TaxpayerID
}

type t3SlipAt struct {
	Seq event.Seq
	event.T3Slip
}

// rocKey is a pool and the year of a return of capital's record date.
type rocKey struct {
	poolKey
	year int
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
	rates    *fx.Table // Bank of Canada rates; nil when every amount is in CAD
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
	cash     map[cashKey]*ledger.CashPool // foreign currency held (cash.go)
	held     holdings                     // units and cash by account (t1135.go)
	t1135    map[event.TaxpayerID]map[int]*t1135Annual
	excluded []ledger.Excluded
	// dividends are spin-off shares received without the 86.1 election
	// (decision 0049), by taxpayer.
	dividends map[event.TaxpayerID][]ledger.DividendInKind
	// rocApplied totals each pool's return-of-capital amounts by record-date
	// year, in CAD, for the T3 box 42 check (decision 0045).
	rocApplied map[rocKey]money.Amount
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
			foreignProperty: map[event.SecurityID]bool{},

			securityCurrency: map[event.SecurityID]string{},
			location:         map[event.AccountID]event.AccountLocation{},
			elections:        map[election]string{},
		},
		traded:      map[event.SecurityID]bool{},
		tickers:     map[event.SecurityID]string{},
		classOf:     map[event.Seq]event.Classification{},
		fraction:    map[event.Seq]money.Quantity{},
		pending:     map[event.Seq][]addition{},
		claimed:     map[event.Seq]event.Seq{},
		pools:       map[poolKey]*ledger.Pool{},
		cash:        map[cashKey]*ledger.CashPool{},
		held:        holdings{units: map[accountKey]money.Quantity{}, cash: map[cashAccountKey]money.Quantity{}},
		t1135:       map[event.TaxpayerID]map[int]*t1135Annual{},
		provisional: map[poolKey]bool{},
		rocApplied:  map[rocKey]money.Amount{},
		dividends:   map[event.TaxpayerID][]ledger.DividendInKind{},
	}
	for _, e := range sorted {
		if t, ok := tradeOf(e.Event); ok {
			s.traded[t.Security] = true
		}
		for _, sec := range corporateSecurities(e.Event) {
			s.traded[sec] = true
		}
		d, dated := tradeDate(e.Event)
		switch {
		case !dated:
			if err := s.checkHistoricalAttestation(e, sorted); err != nil {
				return nil, err
			}
			s.define(e)
		case d.After(asOf):
			// Not yet known at the as-of date (decision 0004).
		default:
			it := item{entry: e, date: d}
			if !isOpening(e.Event) { // carried in: no year's rules apply
				pack, err := rulepack.Select(d)
				if err != nil {
					return nil, err
				}
				it.pack = pack
			}
			s.items = append(s.items, it)
		}
	}
	// Trade date, then journal sequence (decision 0007), except that on one
	// date an arrival of foreign cash comes before everything else
	// (decision 0050). The sort is stable and items are already in sequence
	// order, so each group keeps journal order.
	slices.SortStableFunc(s.items, func(a, b item) int {
		if c := a.date.Compare(b.date); c != 0 {
			return c
		}
		return cmp.Compare(sameDayGroup(a.entry.Event), sameDayGroup(b.entry.Event))
	})
	for i := range s.items {
		s.items[i].pos = i
	}
	if err := s.checkClassifications(); err != nil {
		return nil, err
	}
	return s, nil
}

// sameDayGroup orders events within one date (decision 0050): 0 for an
// event that brings foreign cash in and spends none (a conversion from CAD,
// a receipt, an opening balance), 1 for everything else.
func sameDayGroup(e event.Event) int {
	switch ev := e.(type) {
	case event.FXConversion:
		if ev.FromCurrency == event.CAD {
			return 0
		}
	case event.ForeignCashReceipt, event.OpeningForeignCash:
		return 0
	}
	return 1
}

func isOpening(e event.Event) bool {
	switch e.(type) {
	case event.OpeningPool, event.OpeningForeignCash:
		return true
	}
	return false
}

// apply runs the rules for one dated event, in rule order.
func (s *state) apply(it item) error {
	if err := s.businessForeignCash(it); err != nil {
		return err
	}
	switch e := it.entry.Event.(type) {
	case event.Buy:
		if s.capital(it, e.Trade) {
			return s.buy(it, e)
		}
	case event.Sell:
		if s.capital(it, e.Trade) {
			return s.sell(it, e)
		}
	case event.FXConversion:
		return s.conversion(it, e)
	case event.ForeignCashReceipt:
		return s.receiptOrPayment(it, e.ForeignCash, true)
	case event.ForeignCashPayment:
		return s.receiptOrPayment(it, e.ForeignCash, false)
	case event.ForeignCashTransfer:
		return s.transfer(it, e)
	case event.OpeningForeignCash:
		return s.openingCash(it, e)
	case event.TickerChange:
		s.tickerChange(it, e)
	case event.ReturnOfCapital:
		return s.returnOfCapital(it, e)
	case event.ReinvestedDistribution:
		if s.capital(it, tradeView(e)) {
			return s.reinvest(it, e)
		}
	case event.OpeningPool:
		return s.openingPool(it, e)
	case event.Split:
		return s.split(it, e)
	case event.Reorganization:
		return s.reorganization(it, e)
	case event.ElectedTransfer:
		return s.electedTransfer(it, e)
	case event.SpinOff:
		return s.spinOff(it, e)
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
	case event.FXConversion:
		return e.Date, true
	case event.ForeignCashReceipt:
		return e.Date, true
	case event.ForeignCashPayment:
		return e.Date, true
	case event.ForeignCashTransfer:
		return e.Date, true
	case event.OpeningForeignCash:
		return e.Date, true
	case event.Reorganization:
		return e.Date, true
	case event.ElectedTransfer:
		return e.Date, true
	case event.SpinOff:
		return e.Date, true
	}
	return date.Date{}, false
}

// define records an undated event in the context. The journal has already
// checked references, so this cannot fail.
// Compute also accepts raw active entries. Fail closed on invalid attestation
// references rather than mutating a different definition or dereferencing nil.
func (s *state) checkHistoricalAttestation(entry journal.Entry, entries []journal.Entry) error {
	target := func(seq event.Seq) event.Event {
		i, ok := slices.BinarySearchFunc(entries, seq, func(e journal.Entry, seq event.Seq) int { return cmp.Compare(e.Seq, seq) })
		if !ok || seq >= entry.Seq {
			return nil
		}
		return entries[i].Event
	}
	switch ev := entry.Event.(type) {
	case event.AttestAccountLocation:
		if err := ev.Validate(); err != nil {
			return err
		}
		def, ok := target(ev.Definition).(event.DefineAccount)
		if !ok || def.ID != ev.Account || s.ctx.location[ev.Account] != "" {
			return cite.ErrBadReference.New("attestation requires the exact, unstated account definition")
		}
	case event.AttestSecuritySFP:
		if err := ev.Validate(); err != nil {
			return err
		}
		def, ok := target(ev.Definition).(event.DefineSecurity)
		_, stated := s.ctx.foreignProperty[ev.Security]
		if !ok || def.ID != ev.Security || stated {
			return cite.ErrBadReference.New("attestation requires the exact, unstated security definition")
		}
	}
	return nil
}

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
	case event.AttestAccountLocation:
		s.ctx.location[ev.Account] = ev.Location
	case event.AttestSecuritySFP:
		s.ctx.foreignProperty[ev.Security] = ev.SpecifiedForeignProperty == event.SFPYes
	case event.DefineAccount:
		s.ctx.accountOwner[ev.ID] = ev.Taxpayer
		s.ctx.location[ev.ID] = ev.Location
	case event.DefineSecurity:
		s.tickers[ev.ID] = ev.Ticker
		s.ctx.securityCurrency[ev.ID] = ev.Currency
		if ev.SpecifiedForeignProperty != nil {
			s.ctx.foreignProperty[ev.ID] = *ev.SpecifiedForeignProperty
		}
	case event.Classify:
		s.ctx.classifications[ev.Security] = append(s.ctx.classifications[ev.Security], classifyAt{e.Seq, ev.Classification})
	case event.RegisteredRepurchaseDeclaration:
		s.ctx.declarations[ev.Sale] = ev
	case event.T3Slip:
		s.ctx.t3Slips = append(s.ctx.t3Slips, t3SlipAt{e.Seq, ev})
	case event.SpinOffElection:
		s.ctx.elections[election{ev.SpinOff, ev.Taxpayer}] = ev.Attest
	case event.RolloverElectionOut:
		s.ctx.elections[election{ev.Reorganization, ev.Taxpayer}] = ev.Attest
	}
}

func (s *state) result() *ledger.Result {
	r := &ledger.Result{AsOf: s.asOf, Pools: []ledger.Pool{}, Cash: s.cashPools(), Excluded: append([]ledger.Excluded{}, s.excluded...)}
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
