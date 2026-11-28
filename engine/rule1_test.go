package engine

import (
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
)

// unclassified defines T1, A1 and S1 without classifying S1 (seq 1-3).
const unclassified = `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","currency":"CAD"}
`

func withOverride(line, classification string) string {
	return strings.Replace(line, `"currency":"CAD"}`, `"currency":"CAD","classification":"`+classification+`"}`, 1)
}

// A per-event override applies even when the security is unclassified
// (decision 0005).
func TestOverrideWithoutSecurityClassification(t *testing.T) {
	in := unclassified + withOverride(trade("buy", "2025-02-03", "10", "100"), "business")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Excluded) != 1 || res.Excluded[0].Seq != 4 {
		t.Errorf("excluded = %+v, want seq 4", res.Excluded)
	}
}

// A per-event override beats the security's classification.
func TestOverrideBeatsSecurityClassification(t *testing.T) {
	in := defs + trade("buy", "2025-02-03", "10", "100") + withOverride(trade("buy", "2025-02-04", "10", "100"), "business")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Excluded) != 1 || res.Excluded[0].Seq != 6 {
		t.Errorf("excluded = %+v, want only seq 6", res.Excluded)
	}
}

func TestRepeatedSameClassificationIsNotAConflict(t *testing.T) {
	in := defs + `{"kind":"classify","security":"S1","classification":"capital"}` + "\n" + trade("buy", "2025-02-03", "10", "100")
	if _, err := Compute(load(t, in), dt(t, "2025-12-31"), nil); err != nil {
		t.Errorf("repeating the same classification: %v", err)
	}
}

// Disagreement only matters for a traded security (decision 0005, point 6),
// and a trade after the as-of date still counts as a trade in the journal.
func TestConflictNeedsATrade(t *testing.T) {
	conflict := unclassified +
		`{"kind":"classify","security":"S1","classification":"capital"}` + "\n" +
		`{"kind":"classify","security":"S1","classification":"business"}` + "\n"
	if _, err := Compute(load(t, conflict), dt(t, "2025-12-31"), nil); err != nil {
		t.Errorf("untraded security with disagreeing classifications: %v", err)
	}
	_, err := Compute(load(t, conflict+trade("buy", "2026-03-01", "1", "1")), dt(t, "2025-12-31"), nil)
	if !cite.IsCode(err, cite.ErrClassificationChange) {
		t.Errorf("err = %v, want %s", err, cite.ErrClassificationChange)
	}
}

// Reversing the wrong classification resolves the conflict (decision 0014).
func TestReversalResolvesConflict(t *testing.T) {
	in := defs + trade("buy", "2025-02-03", "10", "100") +
		`{"kind":"classify","security":"S1","classification":"business"}` + "\n" +
		`{"kind":"reversal","target":4}` + "\n"
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Excluded) != 1 {
		t.Errorf("after reversing the capital classification the buy is business: %+v", res.Excluded)
	}
}

// An opening position in a business-classified security sits in the
// business units bucket, so selling it is not an oversell. Both events are
// listed as excluded (review of PR #2).
func TestBusinessOpeningPoolThenSell(t *testing.T) {
	in := unclassified +
		`{"kind":"classify","security":"S1","classification":"business"}` + "\n" +
		`{"kind":"opening_pool","taxpayer":"T1","security":"S1","date":"2024-12-31","units":"100","acb":"1000","attestation":"statements"}` + "\n" +
		trade("sell", "2025-03-03", "50", "700")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Excluded) != 2 || res.Excluded[0].Seq != 5 || res.Excluded[1].Seq != 6 {
		t.Errorf("excluded = %+v, want seq 5 and 6", res.Excluded)
	}
	if len(res.Pools) != 0 {
		t.Errorf("pools = %+v, want none", res.Pools)
	}
}
