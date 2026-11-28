// Package rulepack holds the per-tax-year rule packs.
//
// A pack is keyed by its tax year plus effective-date predicates, elections
// and transition rules (05 Part 8: a tax-year label alone is not a complete
// key). Each pack is complete for its year even where the rule code is shared
// (04 §6). The engine selects a pack by an event's trade date (decision 0007)
// and never falls back to the nearest year (decision 0013).
//
// v0.1-core ships 2025 and 2026 packs implementing rules 1-4 of 05.
package rulepack

import (
	"fmt"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
)

// Key identifies a pack.
type Key struct {
	TaxYear       int
	EffectiveFrom date.Date // inclusive
	EffectiveTo   date.Date // inclusive
	// Elections and Transitions name the elections and transition rules the
	// pack assumes. Both are empty for rules 1-4 in 2025 and 2026.
	Elections   []string
	Transitions []string
}

// Covers reports whether d falls within the key's effective range.
func (k Key) Covers(d date.Date) bool {
	return !d.IsZero() && d.Between(k.EffectiveFrom, k.EffectiveTo)
}

// Rule describes one rule of 05 implemented by a pack.
type Rule struct {
	Number  int // rule number in 05
	Title   string
	Reasons []cite.Code
}

// Pack is one tax year's rules and parameters.
type Pack struct {
	Key   Key
	Rules []Rule

	// SuperficialLossWindowDays is the number of days before and after a
	// disposition in the superficial-loss window (inclusive).
	SuperficialLossWindowDays     int
	SuperficialLossWindowCitation cite.Citation
}

func (p Pack) clone() Pack {
	c := p
	c.Key.Elections = slices.Clone(p.Key.Elections)
	c.Key.Transitions = slices.Clone(p.Key.Transitions)
	c.Rules = make([]Rule, len(p.Rules))
	for i, r := range p.Rules {
		r.Reasons = slices.Clone(r.Reasons)
		c.Rules[i] = r
	}
	return c
}

// registry holds the shipped packs in year order. It is validated at init.
var registry = func() []Pack {
	ps := []Pack{pack2025(), pack2026()}
	if err := validate(ps); err != nil {
		panic(err)
	}
	return ps
}()

func validate(ps []Pack) error {
	for i, p := range ps {
		if p.Key.EffectiveFrom.IsZero() || p.Key.EffectiveTo.IsZero() || p.Key.EffectiveTo.Before(p.Key.EffectiveFrom) {
			return fmt.Errorf("rulepack: %d has an invalid effective range", p.Key.TaxYear)
		}
		for _, q := range ps[i+1:] {
			if !p.Key.EffectiveTo.Before(q.Key.EffectiveFrom) && !q.Key.EffectiveTo.Before(p.Key.EffectiveFrom) {
				return fmt.Errorf("rulepack: packs %d and %d overlap", p.Key.TaxYear, q.Key.TaxYear)
			}
		}
	}
	return nil
}

// Packs returns a copy of every shipped pack, in year order.
func Packs() []Pack {
	out := make([]Pack, len(registry))
	for i, p := range registry {
		out[i] = p.clone()
	}
	return out
}

// Select returns a copy of the pack covering d, or E.PACK.NOT_FOUND.
func Select(d date.Date) (Pack, error) {
	for _, p := range registry {
		if p.Key.Covers(d) {
			return p.clone(), nil
		}
	}
	return Pack{}, cite.ErrPackNotFound.Newf("no rule pack covers %s (shipped: 2025, 2026; decision 0013)", d)
}
