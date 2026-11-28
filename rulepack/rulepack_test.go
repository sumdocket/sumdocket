package rulepack

import (
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
)

func d(t *testing.T, s string) date.Date {
	t.Helper()
	v, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestShippedYears(t *testing.T) {
	// Decision 0013: 2025 and 2026.
	ps := Packs()
	if len(ps) != 2 || ps[0].Key.TaxYear != 2025 || ps[1].Key.TaxYear != 2026 {
		t.Fatalf("Packs() years = %v, want [2025 2026]", years(ps))
	}
}

func years(ps []Pack) []int {
	var out []int
	for _, p := range ps {
		out = append(out, p.Key.TaxYear)
	}
	return out
}

func TestSelectionAtYearBoundaries(t *testing.T) {
	cases := map[string]int{
		"2025-01-01": 2025,
		"2025-12-31": 2025,
		"2026-01-01": 2026,
		"2026-12-31": 2026,
	}
	for in, want := range cases {
		p, err := Select(d(t, in))
		if err != nil {
			t.Errorf("Select(%s): %v", in, err)
			continue
		}
		if p.Key.TaxYear != want {
			t.Errorf("Select(%s) = %d, want %d", in, p.Key.TaxYear, want)
		}
	}
}

// No fallback to the nearest year (decision 0013).
func TestNoPackIsAnError(t *testing.T) {
	for _, in := range []string{"2024-12-31", "2027-01-01", "2020-06-01"} {
		if _, err := Select(d(t, in)); !cite.IsCode(err, cite.ErrPackNotFound) {
			t.Errorf("Select(%s) err = %v, want %s", in, err, cite.ErrPackNotFound)
		}
	}
	if _, err := Select(date.Date{}); !cite.IsCode(err, cite.ErrPackNotFound) {
		t.Errorf("Select(zero) err = %v", err)
	}
}

// 05 Part 8: a tax-year label alone is not a complete key.
func TestKeyHasEffectiveDates(t *testing.T) {
	for _, p := range Packs() {
		k := p.Key
		if k.EffectiveFrom.IsZero() || k.EffectiveTo.IsZero() {
			t.Errorf("%d: effective dates missing", k.TaxYear)
		}
		if k.EffectiveFrom.Year() != k.TaxYear || k.EffectiveTo.Year() != k.TaxYear {
			t.Errorf("%d: effective range %s..%s outside the tax year", k.TaxYear, k.EffectiveFrom, k.EffectiveTo)
		}
		if k.EffectiveTo.Before(k.EffectiveFrom) {
			t.Errorf("%d: empty range", k.TaxYear)
		}
	}
}

func TestNoOverlap(t *testing.T) {
	ps := Packs()
	for i := range ps {
		for j := i + 1; j < len(ps); j++ {
			a, b := ps[i].Key, ps[j].Key
			if !a.EffectiveTo.Before(b.EffectiveFrom) && !b.EffectiveTo.Before(a.EffectiveFrom) {
				t.Errorf("packs %d and %d overlap", a.TaxYear, b.TaxYear)
			}
		}
	}
	if err := validate(ps); err != nil {
		t.Errorf("validate(shipped packs): %v", err)
	}
	overlapping := []Pack{ps[0], ps[0]}
	if err := validate(overlapping); err == nil {
		t.Error("validate should reject overlapping packs")
	}
}

// Every pack is complete for its year: it lists rules 1-4, each with
// registered reason codes.
func TestEveryPackListsRulesOneToFour(t *testing.T) {
	for _, p := range Packs() {
		got := map[int]bool{}
		for _, r := range p.Rules {
			got[r.Number] = true
			if r.Title == "" || len(r.Reasons) == 0 {
				t.Errorf("%d rule %d: missing title or reasons", p.Key.TaxYear, r.Number)
			}
			for _, code := range r.Reasons {
				if _, err := cite.Lookup(code); err != nil {
					t.Errorf("%d rule %d: %v", p.Key.TaxYear, r.Number, err)
				}
			}
		}
		for n := 1; n <= 4; n++ {
			if !got[n] {
				t.Errorf("%d: rule %d missing", p.Key.TaxYear, n)
			}
		}
	}
}

func TestParameters(t *testing.T) {
	for _, p := range Packs() {
		if p.SuperficialLossWindowDays != 30 {
			t.Errorf("%d: window = %d days, want 30 (ITA 54)", p.Key.TaxYear, p.SuperficialLossWindowDays)
		}
		if len(p.SuperficialLossWindowCitation.URL) == 0 {
			t.Errorf("%d: window parameter has no citation", p.Key.TaxYear)
		}
	}
}

// Packs are independent values: changing a returned pack does not change
// the registry or the other year.
func TestPacksAreCopies(t *testing.T) {
	ps := Packs()
	ps[0].Rules[0].Title = "tampered"
	ps[0].SuperficialLossWindowDays = 1
	again := Packs()
	if again[0].Rules[0].Title == "tampered" || again[0].SuperficialLossWindowDays == 1 {
		t.Error("registry mutated through Packs()")
	}
	p, err := Select(d(t, "2025-06-16"))
	if err != nil {
		t.Fatal(err)
	}
	p.Rules[0].Title = "tampered"
	q, _ := Select(d(t, "2025-06-16"))
	if q.Rules[0].Title == "tampered" {
		t.Error("registry mutated through Select()")
	}
}
