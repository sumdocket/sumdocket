package engine

import (
	"maps"

	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/money"
)

// tradePositions maintains contributions for plain CAD trade journals. More
// complex journals keep the general scanner: apportioned account costs, FX
// and corporate actions do not need a second implementation.
type tradePositions struct {
	byTaxpayer map[event.TaxpayerID]*tradePosition
	poolCosts  map[poolKey]money.Amount
}

type tradePosition struct {
	cost       money.Amount
	relevant   int
	undeclared map[event.SecurityID]int
	unlocated  map[event.AccountID]int
	business   map[event.SecurityID]int
}

func (s *state) newTradePositions() *tradePositions {
	for _, it := range s.items {
		switch it.entry.Event.(type) {
		case event.Buy, event.Sell:
			tr, _ := tradeOf(it.entry.Event)
			sfp, attested := s.ctx.foreignProperty[tr.Security]
			if tr.Currency != event.CAD ||
				(s.ctx.location[tr.Account] == event.OutsideCanada && attested && !sfp && !s.ctx.isBusiness(tr.Security)) {
				return nil
			}
		case event.TickerChange:
			// Ticker changes don't move holdings or change the static definitions.
		default:
			return nil
		}
	}
	p := &tradePositions{byTaxpayer: make(map[event.TaxpayerID]*tradePosition, len(s.ctx.taxpayers)), poolCosts: map[poolKey]money.Amount{}}
	for tp := range s.ctx.taxpayers {
		p.byTaxpayer[tp] = &tradePosition{
			undeclared: map[event.SecurityID]int{}, unlocated: map[event.AccountID]int{}, business: map[event.SecurityID]int{},
		}
	}
	return p
}

func (p *tradePositions) snapshot(s *state, it item, k accountKey, wasHeld bool, isTrade bool) {
	if isTrade {
		p.updateCost(s, poolKey{k.tp, k.sec})
	}
	// A superficial loss can add cost to a replacement pool (including
	// another taxpayer's pool) after applying the trade itself.
	for _, a := range s.pending[it.entry.Seq] {
		p.updateCost(s, a.pool)
	}
	for tp, pos := range p.byTaxpayer {
		years := s.t1135[tp]
		if years == nil {
			years = map[int]*t1135Annual{}
			s.t1135[tp] = years
		}
		y := it.date.Year()
		stats := years[y]
		first := stats == nil
		if first {
			stats = newT1135Annual()
			years[y] = stats
			// The previous year's position remains frozen for carry-in.
			copyMembership(pos.undeclared, stats.last.undeclared)
			copyMembership(pos.unlocated, stats.last.unlocated)
			copyMembership(pos.business, stats.last.business)
		}
		if isTrade && tp == k.tp {
			if held := !s.held.units[k].IsZero(); held != wasHeld {
				pos.move(s, k, stats, held)
			}
		}
		if first {
			// Only the first event's resulting position goes into the
			// annual union. January 1 carry-in is handled separately.
			maps.Copy(stats.undeclared, stats.last.undeclared)
			maps.Copy(stats.unlocated, stats.last.unlocated)
			maps.Copy(stats.business, stats.last.business)
		}
		stats.last.date, stats.last.cost, stats.last.relevant = it.date, pos.cost, pos.relevant > 0
		stats.relevant = stats.relevant || stats.last.relevant
		if pos.cost.Cmp(stats.maxCost) > 0 {
			stats.maxCost, stats.firstReached = pos.cost, it.date
		}
	}
}

func (p *tradePositions) updateCost(s *state, k poolKey) {
	if !s.ctx.foreignProperty[k.security] {
		return
	}
	pos := p.byTaxpayer[k.taxpayer]
	if pos == nil {
		return
	}
	next := money.Amount{}
	if pool := s.pools[k]; pool != nil && !pool.Units.IsZero() {
		next = pool.ACB
	}
	prior := p.poolCosts[k]
	if next.Equal(prior) {
		return
	}
	pos.cost = pos.cost.Add(next.Sub(prior))
	if next.IsZero() {
		delete(p.poolCosts, k)
	} else {
		p.poolCosts[k] = next
	}
}

func (p *tradePosition) move(s *state, k accountKey, stats *t1135Annual, held bool) {
	delta := -1
	if held {
		delta = 1
	}
	sfp, attested := s.ctx.foreignProperty[k.sec]
	location := s.ctx.location[k.account]
	if s.ctx.securityCurrency[k.sec] != event.CAD || (attested && sfp) || location == event.OutsideCanada {
		p.relevant += delta
	}
	switch {
	case !attested:
		moveMembership(p.undeclared, stats.last.undeclared, stats.undeclared, k.sec, delta)
	case s.ctx.isBusiness(k.sec):
		if sfp || location == event.OutsideCanada {
			moveMembership(p.business, stats.last.business, stats.business, k.sec, delta)
		}
	case !sfp && location == "":
		moveMembership(p.unlocated, stats.last.unlocated, stats.unlocated, k.account, delta)
	}
}

func copyMembership[K comparable](count map[K]int, last map[K]bool) {
	for key := range count {
		last[key] = true
	}
}

func moveMembership[K comparable](count map[K]int, last, annual map[K]bool, key K, delta int) {
	if next := count[key] + delta; next > 0 {
		count[key], last[key], annual[key] = next, true, true
	} else {
		delete(count, key)
		delete(last, key)
	}
}
