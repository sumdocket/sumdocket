package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/engine"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/journal"
)

// goldenCases maps a golden file in testdata to the fixture it renders.
var goldenCases = map[string]string{
	"r1-01.golden": "R1-01-business-excluded",
	"r2-03.golden": "R2-03-opening-pool",
	"r3-01.golden": "R3-01-averaging",
	"r4-07.golden": "R4-07-provisional",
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
			res, err := engine.Compute(j.Active(), asOf)
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if err := writeLedger(&out, res); err != nil {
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
			code, stdout, stderr := runCLI("ledger", "-as-of", fixtureAsOf(t, fixture), db)
			if code != 0 {
				t.Fatalf("ledger: exit %d: %s", code, stderr)
			}
			if want := golden(t, file); stdout != want {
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
