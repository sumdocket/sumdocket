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
	yearEnd, err := date.Parse(fmt.Sprintf("%04d-12-31", year))
	if err != nil {
		return nil, cite.ErrInvalidEvent.Newf("year %d: %v", year, err)
	}
	pack, err := rulepack.Select(yearEnd)
	if err != nil {
		return nil, err
	}
	s, res, err := compute(entries, asOf, rates)
	if err != nil {
		return nil, err
	}
	if !s.ctx.taxpayers[tp] {
		return nil, cite.ErrBadReference.Newf("taxpayer %s is not defined in the journal", tp)
	}
	if err := foreignActivity(res, tp, year); err != nil {
		return nil, err
	}

	sum := &ledger.YearSummary{
		Taxpayer: tp, Year: year, AsOf: asOf, InclusionRate: pack.InclusionRate,
		Provisional:             asOf.Before(yearEnd),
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
	sum.NetGainOrLoss = sum.TotalGains.Add(sum.TotalLosses)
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
		var net money.Amount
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
			{Line: lines.GainOrLoss, Description: "Total gain or loss: " + section, Amount: sum.NetGainOrLoss},
		}
	}

	sum.Reasons = []cite.Code{cite.InclusionRate}
	if sum.NetCapitalLoss.Sign() > 0 || len(sum.EarlierNetCapitalLosses) > 0 {
		sum.Reasons = append(sum.Reasons, cite.LossCarryover)
	}
	sum.Reasons = append(sum.Reasons, cite.ReportDispositions)
	return sum, nil
}

// foreignActivity refuses a summary for a year with foreign-currency
// activity until the currency gains are summarized (slice D task D5):
// without them the summary would leave out currency gains and losses.
func foreignActivity(res *ledger.Result, tp event.TaxpayerID, year int) error {
	for _, p := range res.Pools {
		for _, r := range p.Rows {
			if p.Taxpayer == tp && r.Date.Year() == year && r.FX != nil {
				return cite.ErrNonCAD.Newf("seq %d: %d has %s amounts; year summaries with foreign currency wait for the currency gains (slice D task D5)",
					r.Seq, year, r.FX.Currency)
			}
		}
	}
	for _, c := range res.Cash {
		for _, r := range c.Rows {
			if c.Taxpayer == tp && r.Date.Year() == year {
				return cite.ErrNonCAD.Newf("seq %d: %d has %s cash activity; year summaries with foreign currency wait for the currency gains (slice D task D5)",
					r.Seq, year, c.Currency)
			}
		}
	}
	return nil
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
