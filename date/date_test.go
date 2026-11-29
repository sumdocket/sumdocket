package date

import (
	"errors"
	"testing"
)

func mustParse(t *testing.T, s string) Date {
	t.Helper()
	d, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return d
}

func TestParseValid(t *testing.T) {
	for _, s := range []string{"2025-06-16", "2024-02-29", "2026-01-01", "2025-12-31"} {
		if got := mustParse(t, s).String(); got != s {
			t.Errorf("Parse(%q).String() = %q", s, got)
		}
	}
}

func TestParseRejects(t *testing.T) {
	for _, s := range []string{
		"", "2025-6-16", "2025-06-16T00:00:00Z", "2025/06/16", "16-06-2025",
		"2025-02-29", "2025-13-01", "2025-00-10", "2025-04-31", " 2025-06-16", "02025-06-16",
	} {
		if _, err := Parse(s); !errors.Is(err, ErrInvalidDate) {
			t.Errorf("Parse(%q) err = %v, want ErrInvalidDate", s, err)
		}
	}
}

// The superficial-loss window used throughout the plan's fixtures.
func TestAddDaysWindow(t *testing.T) {
	sale := mustParse(t, "2025-06-16")
	if got := sale.AddDays(-30).String(); got != "2025-05-17" {
		t.Errorf("sale-30 = %s, want 2025-05-17", got)
	}
	if got := sale.AddDays(30).String(); got != "2025-07-16" {
		t.Errorf("sale+30 = %s, want 2025-07-16", got)
	}
	// Across year-end (fixture R4-08).
	if got := mustParse(t, "2025-12-15").AddDays(30).String(); got != "2026-01-14" {
		t.Errorf("2025-12-15+30 = %s, want 2026-01-14", got)
	}
}

func TestCompare(t *testing.T) {
	a, b := mustParse(t, "2025-06-16"), mustParse(t, "2025-07-16")
	if a.Compare(b) != -1 || b.Compare(a) != 1 || a.Compare(a) != 0 {
		t.Error("Compare")
	}
	if !a.Before(b) || b.Before(a) || !b.After(a) {
		t.Error("Before/After")
	}
}

func TestYear(t *testing.T) {
	if mustParse(t, "2026-01-01").Year() != 2026 {
		t.Error("Year")
	}
}

func TestZeroValueIsInvalid(t *testing.T) {
	if !(Date{}).IsZero() || mustParse(t, "2025-01-01").IsZero() {
		t.Error("IsZero")
	}
}

func TestMarshalText(t *testing.T) {
	b, err := mustParse(t, "2025-06-16").MarshalText()
	if err != nil || string(b) != "2025-06-16" {
		t.Errorf("MarshalText = %q, %v", b, err)
	}
}

func TestDaysSince(t *testing.T) {
	cases := []struct {
		d, o string
		want int
	}{
		{"2025-01-13", "2025-01-03", 10},
		{"2025-01-03", "2025-01-06", -3},
		{"2025-03-01", "2024-02-28", 367}, // across a leap day
		{"2025-01-01", "2025-01-01", 0},
	}
	for _, c := range cases {
		d, _ := Parse(c.d)
		o, _ := Parse(c.o)
		if got := d.DaysSince(o); got != c.want {
			t.Errorf("%s.DaysSince(%s) = %d, want %d", c.d, c.o, got, c.want)
		}
	}
}
