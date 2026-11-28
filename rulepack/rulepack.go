// Package rulepack holds the per-tax-year rule packs.
//
// A pack is keyed by its tax year and the date range it applies to (05 Part
// 8: a tax-year label alone is not a complete key). Each pack is complete for
// its year even where rule code is shared (04 §6). The engine selects a pack
// by an event's trade date (decision 0007) and never falls back to the
// nearest year (decision 0013).
//
// 2025 and 2026 packs implement the rules of 05 listed in pack(). Their
// core mechanics were unchanged across the 2020-2025 statute snapshots
// inspected in 05 Part 8, so both years are built by the same function.
package rulepack

import (
	"fmt"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
)

// shippedYears lists the tax years with a pack (decision 0013).
var shippedYears = []int{2025, 2026}

// Key identifies a pack: its tax year and the inclusive date range it
// applies to.
type Key struct {
	TaxYear       int
	EffectiveFrom date.Date
	EffectiveTo   date.Date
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
	// disposition in the superficial-loss window, inclusive (ITA 54
	// "superficial loss").
	SuperficialLossWindowDays int
}

// pack builds the pack for year. It returns a new value on every call, so
// callers cannot change each other's packs.
func pack(year int) Pack {
	// Parsing cannot fail: shippedYears are four-digit years.
	from, _ := date.Parse(fmt.Sprintf("%d-01-01", year))
	to, _ := date.Parse(fmt.Sprintf("%d-12-31", year))
	return Pack{
		Key: Key{TaxYear: year, EffectiveFrom: from, EffectiveTo: to},
		Rules: []Rule{
			{1, "Classification precedes ACB", []cite.Code{cite.ClassCapital, cite.ClassBusinessExcluded}},
			{2, "ACB and gain/loss calculation", []cite.Code{cite.ACBAcquisitionCost, cite.GainDisposition, cite.ACBOpeningAttested}},
			{3, "Identical-property averaging", []cite.Code{cite.PoolAdd, cite.PoolAllocate, cite.IdentityTickerChange}},
			{4, "Superficial loss (two tests)", []cite.Code{
				cite.SLDenied, cite.SLACBAdd, cite.SLPartial, cite.SLRegisteredPermanent, cite.SLProvisional,
			}},
			{6, "Return of capital and T3 box 42", []cite.Code{cite.ROCReduce, cite.ROCExcessGain, cite.ROCNegativeIncrease}},
			{7, "Phantom/reinvested distributions and DRIPs", []cite.Code{cite.DistReinvested}},
			{8, "Splits and consolidations", []cite.Code{cite.SplitUnits, cite.FractionDisposed}},
		},
		SuperficialLossWindowDays: 30,
	}
}

// Packs returns every shipped pack, in year order.
func Packs() []Pack {
	var out []Pack
	for _, y := range shippedYears {
		out = append(out, pack(y))
	}
	return out
}

// Select returns the pack whose date range contains d, or E.PACK.NOT_FOUND.
func Select(d date.Date) (Pack, error) {
	if !d.IsZero() && slices.Contains(shippedYears, d.Year()) {
		return pack(d.Year()), nil
	}
	return Pack{}, cite.ErrPackNotFound.Newf("no rule pack covers %s (shipped: %v; decision 0013)", d, shippedYears)
}
