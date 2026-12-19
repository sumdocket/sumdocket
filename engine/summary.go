package engine

import (
	"cmp"
	"fmt"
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

// Rules 12, 19 and 20: the year summary (05; decisions 0022, 0023).
//
// It lists every actual and deemed disposition of the taxpayer in the year,
// nets gains and losses, applies the year's inclusion rate, reports earlier
// net capital losses without applying them, and maps the totals to the
// year's Schedule 3 lines when that mapping is verified.

// Summarize returns tp's summary for tax year as of asOf. It is provisional
// if the year is not over at asOf or any of its rows is provisional.
func Summarize(entries []journal.Entry, asOf date.Date, rates *fx.Table, tp event.TaxpayerID, year int) (*ledger.YearSummary, error) {
	yearEnd, pack, err := yearRules(year)
	if err != nil {
		return nil, err
	}
	e, err := Evaluate(entries, asOf, rates)
	if err != nil {
		return nil, err
	}
	return e.summarize(tp, year, yearEnd, pack)
}

// Evaluation is the result of applying the journal as of one date, suitable
// for obtaining multiple year summaries without running the ledger again.
// Keep the original inputs unchanged while using the evaluation; release it
// when its remaining summaries are no longer needed.
type Evaluation struct {
	state  *state
	result *ledger.Result
	asOf   date.Date
}

// Evaluate applies entries and rates as Compute does. As with Compute,
// entries are normally journal.Journal.Active, their input order does not
// matter, and rates may be nil for a journal with only CAD amounts.
func Evaluate(entries []journal.Entry, asOf date.Date, rates *fx.Table) (*Evaluation, error) {
	s, res, err := compute(entries, asOf, rates)
	if err != nil {
		return nil, err
	}
	return &Evaluation{state: s, result: res, asOf: asOf}, nil
}

// DispositionYears returns tp's sorted calendar years with a disposition
// in the capital ledger. Currency dispositions alone do not add a year.
func (e *Evaluation) DispositionYears(tp event.TaxpayerID) []int {
	seen := make(map[int]bool)
	var years []int
	for _, p := range e.result.Pools {
		if p.Taxpayer != tp {
			continue
		}
		for _, r := range p.Rows {
			if year := r.Date.Year(); r.Disposition != nil && !seen[year] {
				seen[year] = true
				years = append(years, year)
			}
		}
	}
	slices.Sort(years)
	return years
}

// Summary returns the same year-summary fields as Summarize for the
// evaluation's inputs and as-of date.
func (e *Evaluation) Summary(tp event.TaxpayerID, year int) (*ledger.YearSummary, error) {
	yearEnd, pack, err := yearRules(year)
	if err != nil {
		return nil, err
	}
	return e.summarize(tp, year, yearEnd, pack)
}

// yearRules validates the requested tax year before a standalone evaluation.
func yearRules(year int) (date.Date, rulepack.Pack, error) {
	yearEnd, err := date.Parse(fmt.Sprintf("%04d-12-31", year))
	if err != nil {
		return date.Date{}, rulepack.Pack{}, cite.ErrInvalidEvent.Newf("year %d: %v", year, err)
	}
	pack, err := rulepack.Select(yearEnd)
	return yearEnd, pack, err
}

func (e *Evaluation) summarize(tp event.TaxpayerID, year int, yearEnd date.Date, pack rulepack.Pack) (*ledger.YearSummary, error) {
	s, res, asOf := e.state, e.result, e.asOf
	if !s.ctx.taxpayers[tp] {
		return nil, cite.ErrBadReference.Newf("taxpayer %s is not defined in the journal", tp)
	}

	sum := &ledger.YearSummary{
		Taxpayer: tp, Year: year, AsOf: asOf, InclusionRate: pack.InclusionRate,
		Provisional:             pack.Preview || asOf.Before(yearEnd),
		Dispositions:            dispositions(res, tp, year),
		EarlierNetCapitalLosses: []ledger.LossBalance{},
	}
	for _, p := range res.Pools {
		for _, r := range p.Rows {
			if p.Taxpayer == tp && r.Date.Year() == year && r.Status == ledger.Provisional {
				sum.Provisional = true
			}
		}
	}
	for _, d := range sum.Dispositions {
		sum.TotalProceeds = sum.TotalProceeds.Add(d.Proceeds)
		if d.Allowed.Sign() > 0 {
			sum.TotalGains = sum.TotalGains.Add(d.Allowed)
		} else {
			sum.TotalLosses = sum.TotalLosses.Add(d.Allowed)
		}
	}
	shares := sum.TotalGains.Add(sum.TotalLosses)
	sum.Currency = currencySummary(res, tp, year, pack.CurrencyExclusion)
	sum.NetGainOrLoss = shares.Add(reportable(sum.Currency))
	sum.TaxableCapitalGain, sum.NetCapitalLoss = atInclusionRate(sum.NetGainOrLoss, pack.InclusionRate)

	// Earlier net capital losses, reported as entered or computed and never
	// adjusted or summed across years (decision 0022).
	for _, b := range s.ctx.lossBalances[tp] {
		if b.Year < year {
			sum.EarlierNetCapitalLosses = append(sum.EarlierNetCapitalLosses, ledger.LossBalance{
				Year: b.Year, NetCapitalLoss: b.Amount, Source: fmt.Sprintf("opening_loss_balance seq %d", b.Seq),
			})
		}
	}
	for _, earlier := range rulepack.Packs() {
		y := earlier.Key.TaxYear
		if y >= year {
			continue
		}
		net := reportable(currencySummary(res, tp, y, earlier.CurrencyExclusion))
		for _, d := range dispositions(res, tp, y) {
			net = net.Add(d.Allowed)
		}
		if _, loss := atInclusionRate(net, earlier.InclusionRate); loss.Sign() > 0 {
			sum.EarlierNetCapitalLosses = append(sum.EarlierNetCapitalLosses, ledger.LossBalance{
				Year: y, NetCapitalLoss: loss, Source: fmt.Sprintf("computed from the %d dispositions", y),
			})
		}
	}
	slices.SortStableFunc(sum.EarlierNetCapitalLosses, func(a, b ledger.LossBalance) int { return cmp.Compare(a.Year, b.Year) })

	if lines := pack.Schedule3; lines != nil {
		const section = "publicly traded shares, mutual fund units and other shares"
		sum.Schedule3 = []ledger.Schedule3Line{
			{Line: lines.Proceeds, Description: "Total proceeds of disposition: " + section, Amount: sum.TotalProceeds},
			{Line: lines.GainOrLoss, Description: "Total gain or loss: " + section, Amount: shares},
		}
		if c := sum.Currency; c != nil && !c.Reportable.IsZero() {
			const other = "bonds, debentures, promissory notes, and other similar properties (foreign currency)"
			sum.Schedule3 = append(sum.Schedule3,
				ledger.Schedule3Line{Line: lines.OtherProceeds, Description: "Total proceeds of disposition: " + other, Amount: c.Proceeds},
				ledger.Schedule3Line{Line: lines.OtherGainOrLoss, Description: "Total gain or loss: " + other, Amount: c.Reportable})
		}
	}

	for _, d := range s.dividends[tp] {
		if d.Date.Year() == year {
			d.Reasons = slices.Clone(d.Reasons)
			sum.DividendsInKind = append(sum.DividendsInKind, d)
		}
	}
	sum.T3 = s.t3Summary(tp, year)
	if t3 := sum.T3; t3 != nil && pack.Schedule3 != nil && s.hasBox21(tp, year) {
		sum.Schedule3 = append(sum.Schedule3, ledger.Schedule3Line{Line: pack.Schedule3.T3CapitalGains,
			Description: "Capital gains (or losses) from T3 information slips", Amount: t3.CapitalGains})
	}

	sum.T1135, sum.T1135Refused = s.t1135Flag(tp, year, pack)

	sum.Reasons = []cite.Code{cite.InclusionRate}
	if sum.NetCapitalLoss.Sign() > 0 || len(sum.EarlierNetCapitalLosses) > 0 {
		sum.Reasons = append(sum.Reasons, cite.LossCarryover)
	}
	sum.Reasons = append(sum.Reasons, cite.ReportDispositions)
	return sum, nil
}

// t3Note says how the T3 section relates to the rest of the summary
// (decision 0045).
const t3Note = "Slips change no ACB. Box 21 is reported on its own Schedule 3 line and is not included in " +
	"the totals above. A box 42 that differs, or cannot be tied to one security, is for you to resolve " +
	"with the issuer's per-unit breakdown (decision 0045)."

// t3Summary reports tp's T3 slips for year, or nil when there are none.
func (s *state) t3Summary(tp event.TaxpayerID, year int) *ledger.T3Summary {
	var t3 *ledger.T3Summary
	for _, slip := range s.ctx.t3Slips {
		if slip.Taxpayer != tp || slip.Year != year {
			continue
		}
		if t3 == nil {
			t3 = &ledger.T3Summary{Checks: []ledger.Box42Check{}, Note: t3Note, Reasons: []cite.Code{}}
		}
		if slip.Box21 != nil {
			t3.CapitalGains = t3.CapitalGains.Add(*slip.Box21)
		}
		if slip.Box42 == nil {
			continue
		}
		c := ledger.Box42Check{Seq: slip.Seq, Issuer: slip.Issuer, Security: slip.Security, Box42: *slip.Box42}
		applied := s.rocApplied[rocKey{poolKey{tp, slip.Security}, year}]
		switch {
		case slip.Security == "":
			c.Status, c.Reasons = ledger.Box42Unallocatable, []cite.Code{cite.SlipUnallocatable}
		case applied.Equal(c.Box42):
			c.ROCApplied, c.Status, c.Reasons = applied, ledger.Box42Matches, []cite.Code{cite.SlipBox42Matches}
		default:
			c.ROCApplied, c.Status, c.Reasons = applied, ledger.Box42Differs, []cite.Code{cite.SlipBox42Mismatch}
		}
		t3.Checks = append(t3.Checks, c)
	}
	if t3 != nil && s.hasBox21(tp, year) {
		t3.Reasons = []cite.Code{cite.ReportT3Gains}
	}
	return t3
}

// hasBox21 reports whether any of tp's T3 slips for year has a box 21.
func (s *state) hasBox21(tp event.TaxpayerID, year int) bool {
	for _, slip := range s.ctx.t3Slips {
		if slip.Taxpayer == tp && slip.Year == year && slip.Box21 != nil {
			return true
		}
	}
	return false
}

// currencyNote says what is still open about the currency lines (decision
// 0036 point 3).
const currencyNote = "Reportable is the net beyond the $200 exclusion. How the exclusion is shown on the " +
	"form (an adjustment line or the computed excess) is not settled by any source found; " +
	"this summary gives the year's actual currency proceeds and the reportable amount (decision 0036)."

// currencySummary nets tp's foreign currency dispositions in year across
// currencies and applies the exclusion (ITA 39(1.1), 39(2); decision 0029).
// It returns nil when there were none.
func currencySummary(res *ledger.Result, tp event.TaxpayerID, year int, exclusion money.Amount) *ledger.CurrencySummary {
	var c *ledger.CurrencySummary
	for _, p := range res.Cash {
		if p.Taxpayer != tp {
			continue
		}
		for _, r := range p.Rows {
			d := r.Disposition
			if d == nil || r.Date.Year() != year {
				continue
			}
			if c == nil {
				c = &ledger.CurrencySummary{Note: currencyNote, Reasons: []cite.Code{cite.CurrencyExclusion}}
			}
			c.Proceeds = c.Proceeds.Add(d.Proceeds)
			if d.Allowed.Sign() > 0 {
				c.Gains = c.Gains.Add(d.Allowed)
			} else {
				c.Losses = c.Losses.Add(d.Allowed)
			}
		}
	}
	if c == nil {
		return nil
	}
	c.Net = c.Gains.Add(c.Losses)
	minusExclusion := money.Amount{}.Sub(exclusion)
	switch {
	case c.Net.Cmp(exclusion) > 0:
		c.Reportable = c.Net.Sub(exclusion)
	case c.Net.Cmp(minusExclusion) < 0:
		c.Reportable = c.Net.Add(exclusion)
	}
	c.Excluded = c.Net.Sub(c.Reportable)
	return c
}

// reportable returns c's reportable amount, or zero for no currency.
func reportable(c *ledger.CurrencySummary) money.Amount {
	if c == nil {
		return money.Amount{}
	}
	return c.Reportable
}

// dispositions lists tp's rows with a disposition in year, by date and
// sequence.
func dispositions(res *ledger.Result, tp event.TaxpayerID, year int) []ledger.Disposed {
	out := []ledger.Disposed{}
	for _, p := range res.Pools {
		if p.Taxpayer != tp {
			continue
		}
		for _, r := range p.Rows {
			d := r.Disposition
			if d == nil || r.Date.Year() != year {
				continue
			}
			out = append(out, ledger.Disposed{
				Seq: r.Seq, Date: r.Date, Security: p.Security, Ticker: p.Ticker, Event: r.Event,
				Units: r.UnitsOut, Proceeds: d.Proceeds, ACBAllocated: d.ACBAllocated, Outlays: d.Outlays,
				GainLoss: d.GainLoss, Denied: d.Denied, PermanentlyDenied: d.PermanentlyDenied,
				Allowed: d.Allowed, Status: r.Status,
			})
		}
	}
	slices.SortFunc(out, func(a, b ledger.Disposed) int {
		return cmp.Or(a.Date.Compare(b.Date), cmp.Compare(a.Seq, b.Seq))
	})
	return out
}

// atInclusionRate splits a net gain or loss into the taxable capital gain or
// the net capital loss (ITA 38, 111), one of which is zero.
func atInclusionRate(net money.Amount, rate money.Quantity) (taxable, netCapitalLoss money.Amount) {
	if net.Sign() > 0 {
		return net.Mul(rate), money.Amount{}
	}
	return money.Amount{}, money.Amount{}.Sub(net).Mul(rate)
}
