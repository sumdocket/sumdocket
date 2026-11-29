package engine

import (
	"testing"

	"github.com/sumdocket/sumdocket/cite"
)

// A year that is not over at the as-of date is provisional, even with no
// open superficial-loss window.
func TestSummaryOfUnfinishedYearIsProvisional(t *testing.T) {
	in := defs + trade("buy", "2025-01-06", "100", "1000") + trade("sell", "2025-03-03", "100", "1500")
	sum, err := Summarize(load(t, in), dt(t, "2025-06-30"), nil, "T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	if !sum.Provisional || sum.NetGainOrLoss.String() != "500" {
		t.Errorf("provisional %v, net %s; want true, 500", sum.Provisional, sum.NetGainOrLoss)
	}
}

func TestSummaryRefusesUnknownTaxpayerAndYear(t *testing.T) {
	entries := load(t, defs)
	if _, err := Summarize(entries, dt(t, "2025-12-31"), nil, "T9", 2025); !cite.IsCode(err, cite.ErrBadReference) {
		t.Errorf("unknown taxpayer: err = %v", err)
	}
	if _, err := Summarize(entries, dt(t, "2025-12-31"), nil, "T1", 2024); !cite.IsCode(err, cite.ErrPackNotFound) {
		t.Errorf("year without a pack: err = %v", err)
	}
}

// Decision 0023: no verified 2026 Schedule 3 mapping, so no lines.
func TestSummary2026HasNoSchedule3(t *testing.T) {
	sum, err := Summarize(load(t, defs), dt(t, "2026-12-31"), nil, "T1", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Schedule3 != nil {
		t.Errorf("2026 schedule 3 = %+v, want none", sum.Schedule3)
	}
}

// A return of capital above ACB is a gain with no proceeds. The summary
// totals gains from each disposition's allowed amount, so the excess counts
// in full and adds nothing to proceeds (decision 0023; review of PR #2).
func TestSummaryCountsReturnOfCapitalExcess(t *testing.T) {
	in := defs + trade("buy", "2025-01-06", "10", "80") +
		`{"kind":"return_of_capital","security":"S1","record_date":"2025-03-31","per_unit":"12","currency":"CAD"}` + "\n"
	sum, err := Summarize(load(t, in), dt(t, "2025-12-31"), nil, "T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	if sum.TotalGains.String() != "40" || !sum.TotalProceeds.IsZero() || sum.NetGainOrLoss.String() != "40" {
		t.Errorf("gains %s, proceeds %s, net %s; want 40, 0, 40", sum.TotalGains, sum.TotalProceeds, sum.NetGainOrLoss)
	}
}

// Shares and currency in one year (05 rule 11; decisions 0029, 0036). The
// shares gain $353 (05's example). The USD paid for them was held at
// $1,262.50 and worth $1,313: a currency gain of $50.50. The US$1,190 the
// sale left, costing $1,666, is converted for C$1,900: another $234. Net
// currency gain $284.50, reportable $84.50 after the $200 exclusion.
func TestSummaryWithSharesAndCurrency(t *testing.T) {
	in := defs + openingUSD("1010", "1262.5") +
		usdTrade("buy", "2025-02-03", "100", "1000", "10") + usdTrade("sell", "2025-08-05", "100", "1200", "10") +
		conversion("2025-09-02", "USD", "1190", "CAD", "1900")
	sum, err := Summarize(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-02-03=1.3000", "2025-08-05=1.4000"), "T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	c := sum.Currency
	if c == nil || c.Proceeds.String() != "3213" || c.Gains.String() != "284.5" || !c.Losses.IsZero() ||
		c.Net.String() != "284.5" || c.Excluded.String() != "200" || c.Reportable.String() != "84.5" || c.Note == "" {
		t.Fatalf("currency = %+v; want proceeds 3213, net 284.5, excluded 200, reportable 84.5", c)
	}
	if sum.NetGainOrLoss.String() != "437.5" || sum.TaxableCapitalGain.String() != "218.75" {
		t.Errorf("net %s, taxable %s; want 437.5 (353 + 84.5) and 218.75", sum.NetGainOrLoss, sum.TaxableCapitalGain)
	}
	want := map[string]string{"13199": "1680", "13200": "353", "15199": "3213", "15300": "84.5"}
	if len(sum.Schedule3) != len(want) {
		t.Fatalf("schedule 3 = %+v; want lines %v", sum.Schedule3, want)
	}
	for _, l := range sum.Schedule3 {
		if want[l.Line] != l.Amount.String() {
			t.Errorf("line %s = %s, want %s (13200 is shares only; currency is on line 6)", l.Line, l.Amount, want[l.Line])
		}
	}
}

// ITA 39(1.1): only the net beyond $200 either way is reported; exactly
// $200 reports nothing and puts nothing on line 6.
func TestCurrencyExclusionBoundaries(t *testing.T) {
	for _, c := range []struct{ cad, reportable string }{
		{"1200", "0"}, {"1200.01", "0.01"}, {"799.99", "-0.01"}, {"800", "0"},
	} {
		in := defs + openingUSD("1000", "1000") + conversion("2025-03-03", "USD", "1000", "CAD", c.cad)
		sum, err := Summarize(load(t, in), dt(t, "2025-12-31"), nil, "T1", 2025)
		if err != nil {
			t.Fatal(err)
		}
		if got := sum.Currency.Reportable.String(); got != c.reportable {
			t.Errorf("converted for %s: reportable %s, want %s", c.cad, got, c.reportable)
		}
		if line6 := len(sum.Schedule3) > 2; line6 != (c.reportable != "0") {
			t.Errorf("converted for %s: schedule 3 = %+v; line 6 only when something is reportable", c.cad, sum.Schedule3)
		}
	}
}
