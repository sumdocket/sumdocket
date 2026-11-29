package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func importerFixture(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", "importer"}, parts...)...)
}

// End to end: import a Wealthsimple export, review nothing, load the
// proposal into a journal that defines the accounts and securities, and
// read the ledger (decision 0040). ACB is 251 + 50 + the 4.99 commission.
func TestImportThenLoad(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "j.db")
	defs := filepath.Join(dir, "defs.jsonl")
	if err := os.WriteFile(defs, []byte(`{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"Synthetic Growth ETF","class":"units","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	fixture := importerFixture("wealthsimple", "testdata", "IW-04-latest-problems")
	proposed := filepath.Join(dir, "proposed.jsonl")
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"init", db},
		{"load", db, defs},
		{"import", "-format", "wealthsimple", "-map", filepath.Join(fixture, "map.txt"), "-out", proposed, filepath.Join(fixture, "activities.csv")},
		{"load", db, proposed},
		{"ledger", "-as-of", "2025-12-31", db},
	} {
		out.Reset()
		if code := run(args, &out, &errOut); code != 0 {
			t.Fatalf("%v: exit %d: %s", args, code, errOut.String())
		}
		if args[0] == "import" && !strings.HasPrefix(out.String(), "proposed 2 events (2 rows mapped, 0 skipped, 6 flagged)") {
			t.Errorf("import output: %s", out.String())
		}
	}
	if !strings.Contains(out.String(), "units 12  ACB 305.99") {
		t.Errorf("ledger after import:\n%s", out.String())
	}
	report, err := os.ReadFile(filepath.Join(dir, "proposed.review.txt"))
	if err != nil || !strings.Contains(string(report), "Rows: 2 mapped to 2 proposed events, 0 skipped, 6 flagged.") {
		t.Errorf("review report: %v\n%s", err, report)
	}
}

func TestImportMapped(t *testing.T) {
	fixture := importerFixture("mapped", "testdata", "IM-01-schema")
	out := filepath.Join(t.TempDir(), "p.jsonl")
	var stdout, stderr bytes.Buffer
	code := run([]string{"import", "-format", "mapped", "-schema", filepath.Join(fixture, "schema.txt"),
		"-map", filepath.Join(fixture, "map.txt"), "-out", out, filepath.Join(fixture, "activities.csv")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	got, _ := os.ReadFile(out)
	want, _ := os.ReadFile(filepath.Join(fixture, "events.jsonl"))
	// The fixture golden uses a placeholder file hash; compare everything else.
	if g, w := strings.Split(string(got), `"sha256"`)[0], strings.Split(string(want), `"sha256"`)[0]; g != w {
		t.Errorf("events:\n%s\nwant\n%s", got, want)
	}
}

func TestImportArguments(t *testing.T) {
	fixture := importerFixture("wealthsimple", "testdata", "IW-02-effective-at")
	csv, mp := filepath.Join(fixture, "activities.csv"), filepath.Join(fixture, "map.txt")
	existing := filepath.Join(t.TempDir(), "p.jsonl")
	if err := os.WriteFile(existing, []byte("edited by hand\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		args []string
		code int
	}{
		"unknown format":     {[]string{"import", "-format", "ibkr", "-map", mp, "-out", "x", csv}, 2},
		"mapped, no schema":  {[]string{"import", "-format", "mapped", "-map", mp, "-out", "x", csv}, 2},
		"schema, not mapped": {[]string{"import", "-format", "wealthsimple", "-schema", mp, "-map", mp, "-out", "x", csv}, 2},
		"no map":             {[]string{"import", "-format", "wealthsimple", "-out", "x", csv}, 2},
		"no export":          {[]string{"import", "-format", "wealthsimple", "-map", mp, "-out", "x"}, 2},
		"existing out":       {[]string{"import", "-format", "wealthsimple", "-map", mp, "-out", existing, csv}, 1},
		"wrong format file":  {[]string{"import", "-format", "questrade", "-map", mp, "-out", filepath.Join(t.TempDir(), "q.jsonl"), csv}, 1},
	}
	for name, c := range cases {
		var stdout, stderr bytes.Buffer
		if code := run(c.args, &stdout, &stderr); code != c.code {
			t.Errorf("%s: exit %d, want %d (%s)", name, code, c.code, stderr.String())
		}
	}
	if b, _ := os.ReadFile(existing); string(b) != "edited by hand\n" {
		t.Error("an existing proposal was replaced")
	}
}
