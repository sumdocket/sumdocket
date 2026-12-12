// Package rulepack holds the per-tax-year rule packs.
//
// A pack is keyed by its tax year and the date range it applies to (05 Part
// 8: a tax-year label alone is not a complete key). Each pack is complete for
// its year even where rule code is shared (04 §6). The engine selects a pack
// by an event's trade date (decision 0007) and never falls back to the
// nearest year (decision 0013).
//
// 2020 through 2026 packs implement the rules of 05 listed in pack(). Their
// core mechanics were unchanged across the 2020-2025 statute snapshots
// inspected in 05 Part 8, so these years are built by the same function.
package rulepack

import (
	"fmt"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/money"
)

// shippedYears lists the tax years with a pack (decision 0013).
var shippedYears = []int{2020, 2021, 2022, 2023, 2024, 2025, 2026, 2027}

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
	// Preview keeps unverified tax years provisional even after year end.
	Preview bool
	// SuperficialLossWindowDays is the number of days before and after a
	// disposition in the superficial-loss window, inclusive (ITA 54
	// "superficial loss").
	SuperficialLossWindowDays int
	// InclusionRate is the fraction of a net capital gain that is taxable
	// (ITA 38; 05 rule 12).
	InclusionRate money.Quantity
	// CurrencyExclusion is the part of an individual's net foreign-currency
	// gain or loss for the year that is not reported (ITA 39(1.1); 05 rule
	// 11; decision 0029).
	CurrencyExclusion money.Amount
	// T1135Threshold: Form T1135 is required when the cost amount of
	// specified foreign property exceeds it at any time in the year (ITA
	// 233.3(3); 05 rule 13).
	T1135Threshold money.Amount
	// T1135PartBThreshold: at or above it at any time, the detailed Part B
	// is required (CRA's Form T1135 wording; decision 0030).
	T1135PartBThreshold money.Amount
	// Schedule3 maps the share and fund totals to that year's Schedule 3
	// lines, or is nil when the mapping is not yet verified (decision 0023).
	Schedule3 *Schedule3Lines
}

// Schedule3Lines are one year's Schedule 3 line numbers: "publicly traded
// shares, mutual fund units ... and other shares", and line 6, "bonds,
// debentures, promissory notes, and other similar properties", where T4037
// lists foreign currencies (decision 0036).
type Schedule3Lines struct {
	Proceeds        string // shares and funds: total proceeds of disposition
	GainOrLoss      string // shares and funds: total gain or loss
	OtherProceeds   string // line 6: total proceeds
	OtherGainOrLoss string // line 6: total gain or loss
	T3CapitalGains  string // capital gains (or losses) from T3 slips, box 21 (decision 0045)
}

// The 2027 preview uses the same parameters for local rollover testing only.
// It has no verified Schedule 3 lines.
// pack builds the pack for year. It returns a new value on every call, so
// callers cannot change each other's packs.
func pack(year int) Pack {
	// Parsing cannot fail: shippedYears are four-digit years.
	from, _ := date.Parse(fmt.Sprintf("%d-01-01", year))
	to, _ := date.Parse(fmt.Sprintf("%d-12-31", year))
	p := Pack{
		Preview: year == 2027,
		Key:     Key{TaxYear: year, EffectiveFrom: from, EffectiveTo: to},
		Rules: []Rule{
			{1, "Classification precedes ACB", []cite.Code{cite.ClassCapital, cite.ClassBusinessExcluded}},
			{2, "ACB and gain/loss calculation", []cite.Code{cite.ACBAcquisitionCost, cite.GainDisposition, cite.ACBOpeningAttested}},
			{3, "Identical-property averaging", []cite.Code{cite.PoolAdd, cite.PoolAllocate, cite.IdentityTickerChange}},
			{4, "Superficial loss (two tests)", []cite.Code{
				cite.SLDenied, cite.SLACBAdd, cite.SLPartial, cite.SLRegisteredPermanent, cite.SLProvisional,
			}},
			{6, "Return of capital and T3 box 42", []cite.Code{
				cite.ROCReduce, cite.ROCExcessGain, cite.ROCNegativeIncrease,
				cite.SlipBox42Matches, cite.SlipBox42Mismatch, cite.SlipUnallocatable,
			}},
			{7, "Phantom/reinvested distributions and DRIPs", []cite.Code{cite.DistReinvested}},
			{8, "Splits and consolidations", []cite.Code{cite.SplitUnits, cite.FractionDisposed}},
			{9, "Conversions, share exchanges and mergers - distinct routes", []cite.Code{
				cite.RolloverConversion, cite.RolloverShareExchange, cite.RolloverReorganization, cite.RolloverAmalgamation,
				cite.RolloverFMVAllocation, cite.ElectedTransfer, cite.ElectedAmountAdjusted,
				cite.ExchangeTaxable, cite.ExchangeElectionOut,
			}},
			{10, "Spin-offs", []cite.Code{cite.SpinOffElected, cite.SpinOffNotElected}},
			{11, "Foreign-currency securities and cash", []cite.Code{
				cite.FXTranslated, cite.FXPrecedingDay, cite.FXROCDateLimitation, cite.FXIntegrated, cite.CashAcquired, cite.CashDisposed,
				cite.CashActualCAD, cite.CashGain, cite.CashLoss, cite.CashRule4NotApplied, cite.CashTransfer, cite.CurrencyExclusion,
			}},
			{12, "Inclusion rate", []cite.Code{cite.InclusionRate}},
			{13, "T1135 (reporting trigger, not an exemption)", []cite.Code{cite.T1135Required, cite.T1135NotRequired, cite.T1135PartBRequired}},
			{19, "Loss ledger", []cite.Code{cite.LossCarryover}},
			{20, "Disposition reporting and records", []cite.Code{cite.ReportDispositions, cite.ReportT3Gains}},
		},
		SuperficialLossWindowDays: 30,
		InclusionRate:             oneHalf,         // 2020 through 2026 (05 rule 12)
		CurrencyExclusion:         twoHundred,      // unchanged 2020-2026 (05 rule 11)
		T1135Threshold:            hundredThousand, // stable 2020-2026 (05 rule 13)
		T1135PartBThreshold:       quarterMillion,
	}
	if lines, ok := schedule3[year]; ok {
		p.Schedule3 = &lines
	}
	return p
}

// oneHalf is the inclusion rate for 2020-2026 (05 rule 12).
var oneHalf, _ = money.ParseQuantity("0.5")

// twoHundred is the ITA 39(1.1) currency exclusion for individuals.
var twoHundred, _ = money.ParseAmount("200")

// The T1135 thresholds (05 rule 13; decision 0030).
var (
	hundredThousand, _ = money.ParseAmount("100000")
	quarterMillion, _  = money.ParseAmount("250000")
)

// schedule3 holds the verified line mappings (decisions 0023, 0036, 0045):
// 2025 from CRA T4037 "Capital Gains - 2025" and the Schedule 3 line text.
// 2026 is not yet verified.
var schedule3 = map[int]Schedule3Lines{
	2025: {Proceeds: "13199", GainOrLoss: "13200", OtherProceeds: "15199", OtherGainOrLoss: "15300", T3CapitalGains: "17600"},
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
