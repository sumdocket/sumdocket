package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/engine"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/journal"
)

// goldenCases maps a golden file in testdata to the fixture it renders.
var goldenCases = map[string]string{
	"r1-01.golden":  "R1-01-business-excluded",
	"r2-03.golden":  "R2-03-opening-pool",
	"r3-01.golden":  "R3-01-averaging",
	"r4-07.golden":  "R4-07-provisional",
	"r11-01.golden": "R11-01-foreign-trade",
	"r11-22.golden": "R11-22-withholding-tax-payment",
	"r9-15.golden":  "R9-15-elected-amount-e3",
}

func fixtureDir(name string) string { return filepath.Join("..", "..", "testdata", "fixtures", name) }

func fixtureAsOf(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir(name), "fixture.md"))
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimPrefix(first, "as-of: ")
}

// fixtureRates reads the rates files a fixture names on its "rates:" lines,
// each keeping the name as written so output is the same on every OS.
func fixtureRates(t *testing.T, name string) (*fx.Table, []*fx.File, []string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir(name), "fixture.md"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, line := range strings.Split(string(b), "\n")[1:] {
		if line == "" {
			break
		}
		if file, ok := strings.CutPrefix(line, "rates: "); ok {
			names = append(names, file)
		}
	}
	var files []*fx.File
	for _, n := range names {
		raw, err := os.ReadFile(filepath.Join(fixtureDir(name), n))
		if err != nil {
			t.Fatal(err)
		}
		f, err := fx.Read(n, bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		return nil, nil, nil
	}
	table, err := fx.Merge(files...)
	if err != nil {
		t.Fatal(err)
	}
	return table, files, names
}

// ratesArgs returns -rates flags for a fixture's rates files, and changes to
// the fixture's directory so the names match the golden output. Paths given
// to the CLI must be absolute when it has rates files.
func ratesArgs(t *testing.T, fixture string) []string {
	t.Helper()
	_, _, names := fixtureRates(t, fixture)
	if len(names) == 0 {
		return nil
	}
	t.Chdir(fixtureDir(fixture))
	var args []string
	for _, n := range names {
		args = append(args, "-rates", n)
	}
	return args
}

func golden(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestFormat renders fixture ledgers computed directly by the engine, with
// no database, and compares them with the hand-reviewed golden output.
func TestFormat(t *testing.T) {
	for file, fixture := range goldenCases {
		t.Run(file, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(fixtureDir(fixture), "events.jsonl"))
			if err != nil {
				t.Fatal(err)
			}
			events, err := eventfile.ReadAll(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			j := journal.New()
			for _, e := range events {
				if _, err := j.Append(e); err != nil {
					t.Fatal(err)
				}
			}
			asOf, err := date.Parse(fixtureAsOf(t, fixture))
			if err != nil {
				t.Fatal(err)
			}
			rates, files, _ := fixtureRates(t, fixture)
			res, err := engine.Compute(j.Active(), asOf, rates)
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if err := writeLedger(&out, res, files); err != nil {
				t.Fatal(err)
			}
			if got, want := out.String(), golden(t, file); got != want {
				t.Errorf("output differs from testdata/%s:\n%s", file, got)
			}
		})
	}
}

func runCLI(args ...string) (code int, stdout, stderr string) {
	var o, e bytes.Buffer
	code = run(args, &o, &e)
	return code, o.String(), e.String()
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"frobnicate"}, {"init"}, {"load", "only-one-arg"}} {
		if code, _, stderr := runCLI(args...); code != 2 || !strings.Contains(stderr, "usage:") {
			t.Errorf("%v: exit %d, stderr %q; want 2 and usage", args, code, stderr)
		}
	}
}

// Decision 0004: there is no default as-of date.
func TestLedgerRequiresAsOf(t *testing.T) {
	code, _, stderr := runCLI("ledger", "journal.db")
	if code != 2 || !strings.Contains(stderr, "-as-of") {
		t.Errorf("exit %d, stderr %q; want 2 and a message about -as-of", code, stderr)
	}
}

// TestEndToEnd drives init, load and ledger through a real SQLite file and
// expects the same output as TestFormat.
func TestEndToEnd(t *testing.T) {
	for file, fixture := range goldenCases {
		t.Run(file, func(t *testing.T) {
			db := filepath.Join(t.TempDir(), "journal.db")
			if code, _, stderr := runCLI("init", db); code != 0 {
				t.Fatalf("init: exit %d: %s", code, stderr)
			}
			if code, _, stderr := runCLI("load", db, filepath.Join(fixtureDir(fixture), "events.jsonl")); code != 0 {
				t.Fatalf("load: exit %d: %s", code, stderr)
			}
			want := golden(t, file) // before ratesArgs changes directory
			args := append([]string{"ledger", "-as-of", fixtureAsOf(t, fixture)}, ratesArgs(t, fixture)...)
			code, stdout, stderr := runCLI(append(args, db)...)
			if code != 0 {
				t.Fatalf("ledger: exit %d: %s", code, stderr)
			}
			if stdout != want {
				t.Errorf("ledger output differs from testdata/%s:\n%s", file, stdout)
			}
		})
	}
}

// An engine refusal exits 1 and names its error code.
func TestEngineRefusal(t *testing.T) {
	db := filepath.Join(t.TempDir(), "journal.db")
	if code, _, stderr := runCLI("init", db); code != 0 {
		t.Fatalf("init: %s", stderr)
	}
	if code, _, stderr := runCLI("load", db, filepath.Join(fixtureDir("R4-10-declaration-missing"), "events.jsonl")); code != 0 {
		t.Fatalf("load: %s", stderr)
	}
	code, _, stderr := runCLI("ledger", "-as-of", "2025-12-31", db)
	if code != 1 || !strings.Contains(stderr, "E.R04.DECLARATION_MISSING") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

// Loading twice appends: the second file's line 1 becomes the next sequence
// number, and the journal re-checks every reference.
func TestLoadAppends(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "journal.db")
	first := filepath.Join(dir, "first.jsonl")
	second := filepath.Join(dir, "second.jsonl")
	if err := os.WriteFile(first, []byte(`{"kind":"define_taxpayer","id":"T1"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte(`{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runCLI("init", db)
	if code, _, stderr := runCLI("load", db, first); code != 0 {
		t.Fatal(stderr)
	}
	code, stdout, stderr := runCLI("load", db, second)
	if code != 0 || !strings.Contains(stdout, "seq 2") {
		t.Errorf("second load: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if code, _, stderr := runCLI("load", db, second); code != 1 || !strings.Contains(stderr, "already defined") {
		t.Errorf("duplicate definition: exit %d, stderr %q", code, stderr)
	}
}

// yearCases maps a golden file to a summary fixture and whether it renders
// the -schedule3 output instead of the full summary.
var yearCases = map[string]struct {
	fixture   string
	schedule3 bool
}{
	"r20-01-year.golden":      {"R20-01-disposition-record", false},
	"r20-01-schedule3.golden": {"R20-01-disposition-record", true},
	"r19-02-year.golden":      {"R19-02-loss-balances-reported", false},
	"r11-09-year.golden":      {"R11-09-currency-net-gain", false},
	"r11-09-schedule3.golden": {"R11-09-currency-net-gain", true},
	"r6-07-year.golden":       {"R6-07-slip-box42-matches", false},
	"r13-01-year.golden":      {"R13-01-threshold-crossed", false},
	"r13-04-year.golden":      {"R13-04-property-not-attested", false},
	"r10-02-year.golden":      {"R10-02-spin-off-not-elected", false},
}

// fixtureSummary reads a summary fixture's "summary: <taxpayer> <year>" line.
func fixtureSummary(t *testing.T, name string) (taxpayer, year string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtureDir(name), "fixture.md"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitN(string(b), "\n", 3)
	taxpayer, year, _ = strings.Cut(strings.TrimPrefix(lines[1], "summary: "), " ")
	return taxpayer, year
}

func TestFormatYear(t *testing.T) {
	for file, c := range yearCases {
		t.Run(file, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(fixtureDir(c.fixture), "events.jsonl"))
			if err != nil {
				t.Fatal(err)
			}
			events, err := eventfile.ReadAll(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			j := journal.New()
			for _, e := range events {
				if _, err := j.Append(e); err != nil {
					t.Fatal(err)
				}
			}
			asOf, err := date.Parse(fixtureAsOf(t, c.fixture))
			if err != nil {
				t.Fatal(err)
			}
			tp, yearText := fixtureSummary(t, c.fixture)
			var year int
			if _, err := fmt.Sscan(yearText, &year); err != nil {
				t.Fatal(err)
			}
			rates, _, _ := fixtureRates(t, c.fixture)
			sum, err := engine.Summarize(j.Active(), asOf, rates, event.TaxpayerID(tp), year)
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if c.schedule3 {
				err = writeSchedule3(&out, sum)
			} else {
				err = writeYear(&out, sum)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, want := out.String(), golden(t, file); got != want {
				t.Errorf("output differs from testdata/%s:\n%s", file, got)
			}
		})
	}
}

// Decision 0023: no verified 2026 mapping, so -schedule3 refuses.
func TestSchedule3Unverified(t *testing.T) {
	j := journal.New()
	if _, err := j.Append(event.DefineTaxpayer{ID: "T1"}); err != nil {
		t.Fatal(err)
	}
	asOf, _ := date.Parse("2026-12-31")
	sum, err := engine.Summarize(j.Active(), asOf, nil, "T1", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeSchedule3(io.Discard, sum); !cite.IsCode(err, cite.ErrSchedule3Unverified) {
		t.Errorf("err = %v, want %s", err, cite.ErrSchedule3Unverified)
	}
}

func TestYearRequiresFlags(t *testing.T) {
	for _, args := range [][]string{
		{"year", "journal.db"},
		{"year", "-as-of", "2025-12-31", "-taxpayer", "T1", "journal.db"},
		{"year", "-as-of", "2025-12-31", "-year", "2025", "journal.db"},
		{"year", "-taxpayer", "T1", "-year", "2025", "journal.db"},
		{"year", "-as-of", "2025-12-31", "-taxpayer", "T1", "-year", "twenty", "journal.db"},
	} {
		if code, _, stderr := runCLI(args...); code != 2 {
			t.Errorf("%v: exit %d (%s), want 2", args, code, stderr)
		}
	}
}

func TestEndToEndYear(t *testing.T) {
	for file, c := range yearCases {
		t.Run(file, func(t *testing.T) {
			db := filepath.Join(t.TempDir(), "journal.db")
			if code, _, stderr := runCLI("init", db); code != 0 {
				t.Fatalf("init: %s", stderr)
			}
			if code, _, stderr := runCLI("load", db, filepath.Join(fixtureDir(c.fixture), "events.jsonl")); code != 0 {
				t.Fatalf("load: %s", stderr)
			}
			tp, year := fixtureSummary(t, c.fixture)
			want := golden(t, file) // before ratesArgs changes directory
			args := []string{"year", "-as-of", fixtureAsOf(t, c.fixture), "-taxpayer", tp, "-year", year}
			args = append(args, ratesArgs(t, c.fixture)...)
			if c.schedule3 {
				args = append(args, "-schedule3")
			}
			code, stdout, stderr := runCLI(append(args, db)...)
			if code != 0 {
				t.Fatalf("year: exit %d: %s", code, stderr)
			}
			if stdout != want {
				t.Errorf("output differs from testdata/%s:\n%s", file, stdout)
			}
		})
	}
}

// The README's quick start must keep working, with the figures it shows.
func TestReadmeQuickStart(t *testing.T) {
	db := filepath.Join(t.TempDir(), "journal.db")
	if code, _, stderr := runCLI("init", db); code != 0 {
		t.Fatalf("init: %s", stderr)
	}
	if code, _, stderr := runCLI("load", db, filepath.Join("..", "..", "examples", "quickstart", "events.jsonl")); code != 0 {
		t.Fatalf("load: %s", stderr)
	}
	code, stdout, stderr := runCLI("ledger", "-as-of", "2025-12-31", db)
	if code != 0 || !strings.Contains(stdout, "units 75  ACB 2310.00") || !strings.Contains(stdout, "-2310.00    75           2310.00    380.00") {
		t.Errorf("ledger: exit %d, stderr %q, stdout:\n%s", code, stderr, stdout)
	}
	code, stdout, stderr = runCLI("year", "-as-of", "2025-12-31", "-taxpayer", "T1", "-year", "2025", db)
	if code != 0 || !strings.Contains(stdout, "taxable capital gain  190.00") {
		t.Errorf("year: exit %d, stderr %q, stdout:\n%s", code, stderr, stdout)
	}
}
