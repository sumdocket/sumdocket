package engine

import (
	"testing"

	"github.com/sumdocket/sumdocket/cite"
)

// A year that is not over at the as-of date is provisional, even with no
// open superficial-loss window.
func TestSummaryOfUnfinishedYearIsProvisional(t *testing.T) {
	in := defs + trade("buy", "2025-01-06", "100", "1000") + trade("sell", "2025-03-03", "100", "1500")
	sum, err := Summarize(load(t, in), dt(t, "2025-06-30"), "T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	if !sum.Provisional || sum.NetGainOrLoss.String() != "500" {
		t.Errorf("provisional %v, net %s; want true, 500", sum.Provisional, sum.NetGainOrLoss)
	}
}

func TestSummaryRefusesUnknownTaxpayerAndYear(t *testing.T) {
	entries := load(t, defs)
	if _, err := Summarize(entries, dt(t, "2025-12-31"), "T9", 2025); !cite.IsCode(err, cite.ErrBadReference) {
		t.Errorf("unknown taxpayer: err = %v", err)
	}
	if _, err := Summarize(entries, dt(t, "2025-12-31"), "T1", 2024); !cite.IsCode(err, cite.ErrPackNotFound) {
		t.Errorf("year without a pack: err = %v", err)
	}
}

// Decision 0023: no verified 2026 Schedule 3 mapping, so no lines.
func TestSummary2026HasNoSchedule3(t *testing.T) {
	sum, err := Summarize(load(t, defs), dt(t, "2026-12-31"), "T1", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Schedule3 != nil {
		t.Errorf("2026 schedule 3 = %+v, want none", sum.Schedule3)
	}
}
