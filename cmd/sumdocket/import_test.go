package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/internal/xlsxtest"
)

func importerFixture(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", "importer"}, parts...)...)
}

func write(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func mustRun(t *testing.T, args ...string) string {
	t.Helper()
	var out, errOut bytes.Buffer
	if code := run(args, &out, &errOut); code != 0 {
		t.Fatalf("%v: exit %d: %s", args, code, errOut.String())
	}
	return out.String()
}

// withoutSources reads an events file and re-encodes every event without
// its source, so an imported file can be compared with a hand-written one.
func withoutSources(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	evs, err := eventfile.ReadAll(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	for i, e := range evs {
		evs[i] = event.WithSource(e, event.Source{})
	}
	var out bytes.Buffer
	if err := eventfile.WriteAll(&out, evs); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// outputs loads defs and then events into a new journal and returns its
// ledger and 2025 year summary for T1.
func outputs(t *testing.T, dir, name, defs, events string) string {
	t.Helper()
	db := filepath.Join(dir, name+".db")
	mustRun(t, "init", db)
	mustRun(t, "load", db, defs)
	mustRun(t, "load", db, events)
	return mustRun(t, "ledger", "-as-of", "2025-12-31", db) +
		mustRun(t, "year", "-as-of", "2025-12-31", "-taxpayer", "T1", "-year", "2025", db)
}

const defs = `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"Example Fund","class":"units","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
`

// equivalent imports export, then checks that the proposal, stripped of its
// sources, is exactly the hand-written events, and that loading either
// gives the same ledger and year summary (decision 0040).
func equivalent(t *testing.T, importArgs []string, export, handWritten string) {
	t.Helper()
	dir := t.TempDir()
	d := write(t, filepath.Join(dir, "defs.jsonl"), defs)
	proposed := filepath.Join(dir, "proposed.jsonl")
	mustRun(t, append(append([]string{"import"}, importArgs...), "-out", proposed, export)...)
	hand := write(t, filepath.Join(dir, "hand.jsonl"), handWritten)
	if got := withoutSources(t, proposed); got != handWritten {
		t.Errorf("proposed events (sources removed):\n%s\nwant\n%s", got, handWritten)
	}
	if got, want := outputs(t, dir, "imported", d, proposed), outputs(t, dir, "hand", d, hand); got != want {
		t.Errorf("ledger and year from the import differ from the hand-written journal:\n%s\n--- want ---\n%s", got, want)
	}
}

const handTrades = `{"kind":"buy","account":"A1","security":"S1","trade_date":"2025-01-06","settlement_date":"2025-01-07","quantity":"10","cost":"251","commission":"4.95","currency":"CAD"}
{"kind":"sell","account":"A1","security":"S1","trade_date":"2025-06-02","settlement_date":"2025-06-03","quantity":"4","proceeds":"120","commission":"4.95","currency":"CAD"}
`

func TestImportQuestradeEquivalent(t *testing.T) {
	dir := t.TempDir()
	const h = "Transaction Date\tSettlement Date\tAction\tSymbol\tDescription\tQuantity\tPrice\tGross Amount\tCommission\tNet Amount\tCurrency\tAccount #\tActivity Type\tAccount Type\n"
	tsv := h +
		"2025-01-06 12:00:00 AM\t2025-01-07 12:00:00 AM\tBuy\tXQZ.TO\tEXAMPLE FUND WE ACTED AS AGENT\t10.00000\t25.10000000\t-251.00\t-4.95\t-255.95\tCAD\t=n:11112222\tTrades\tIndividual margin\n" +
		"2025-01-02 12:00:00 AM\t2025-01-02 12:00:00 AM\tCON\t\tCONTRIBUTION\t0.00000\t0.00000000\t0.00\t0.00\t1000.00\tCAD\t=n:11112222\tDeposits\tIndividual margin\n" +
		"2025-06-02 12:00:00 AM\t2025-06-03 12:00:00 AM\tSell\tXQZ.TO\tEXAMPLE FUND WE ACTED AS AGENT\t-4.00000\t30.00000000\t120.00\t-4.95\t115.05\tCAD\t=n:11112222\tTrades\tIndividual margin\n"
	export := filepath.Join(dir, "Activities.xlsx")
	if err := os.WriteFile(export, xlsxtest.FromTSV(tsv), 0o644); err != nil {
		t.Fatal(err)
	}
	m := write(t, filepath.Join(dir, "map.txt"), "account 11112222: A1\nsecurity XQZ.TO: S1\n")
	equivalent(t, []string{"-format", "questrade", "-map", m}, export, handTrades)
}

func TestImportWealthsimpleEquivalent(t *testing.T) {
	dir := t.TempDir()
	csv := "transaction_date,settlement_date,account_id,account_type,activity_type,activity_sub_type,direction,symbol,name,currency,quantity,unit_price,commission,net_cash_amount\n" +
		"2025-01-06,2025-01-07,WS-1,Non-registered,Trade,BUY,LONG,XQZ,Example Fund,CAD,10,25.10,4.95,-255.95\n" +
		"2025-01-31,,WS-1,Non-registered,MoneyMovement,EFT,,,,CAD,1000,,,1000\n" +
		"2025-06-02,2025-06-03,WS-1,Non-registered,Trade,SELL,LONG,XQZ,Example Fund,CAD,-4,30.00,4.95,115.05\n"
	export := write(t, filepath.Join(dir, "activities.csv"), csv)
	m := write(t, filepath.Join(dir, "map.txt"), "account WS-1: A1\nsecurity XQZ: S1\n")
	equivalent(t, []string{"-format", "wealthsimple", "-map", m}, export, handTrades)
}

func TestImportMappedEquivalent(t *testing.T) {
	dir := t.TempDir()
	csv := "Date,Settle,Type,Account,Ticker,Shares,Gross,Fees,Currency\n" +
		"2025-01-06,2025-01-07,B,X-1,XQZ,10,251.00,4.95,CAD\n" +
		"2025-06-02,2025-06-03,S,X-1,XQZ,-4,120.00,4.95,CAD\n"
	schema := "schema: test\ndate-column: Date\ndate-format: 2006-01-02\nsettlement-column: Settle\naction-column: Type\n" +
		"action B: buy\naction S: sell\naccount-column: Account\nsymbol-column: Ticker\nquantity-column: Shares\n" +
		"amount-column: Gross\ncommission-column: Fees\ncurrency-column: Currency\n"
	export := write(t, filepath.Join(dir, "trades.csv"), csv)
	m := write(t, filepath.Join(dir, "map.txt"), "account X-1: A1\nsecurity XQZ: S1\n")
	s := write(t, filepath.Join(dir, "schema.txt"), schema)
	equivalent(t, []string{"-format", "mapped", "-schema", s, "-map", m}, export, handTrades)
}

// The mapper fixture's whole proposal matches its golden once the file
// hash, which the golden holds as a placeholder, is normalised.
func TestImportMappedFixture(t *testing.T) {
	fixture := importerFixture("mapped", "testdata", "IM-01-schema")
	out := filepath.Join(t.TempDir(), "p.jsonl")
	mustRun(t, "import", "-format", "mapped", "-schema", filepath.Join(fixture, "schema.txt"),
		"-map", filepath.Join(fixture, "map.txt"), "-out", out, filepath.Join(fixture, "activities.csv"))
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	evs, err := eventfile.ReadAll(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	for i, e := range evs {
		src := e.Origin()
		src.SHA256 = strings.Repeat("0", 64)
		evs[i] = event.WithSource(e, src)
	}
	var got bytes.Buffer
	if err := eventfile.WriteAll(&got, evs); err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(filepath.Join(fixture, "events.jsonl"))
	if got.String() != string(want) {
		t.Errorf("events:\n%s\nwant\n%s", got.String(), want)
	}
}

func TestImportOutputPair(t *testing.T) {
	fixture := importerFixture("wealthsimple", "testdata", "IW-02-effective-at")
	csv, mp := filepath.Join(fixture, "activities.csv"), filepath.Join(fixture, "map.txt")
	dir := t.TempDir()

	// The report's name is taken: nothing is written, and the events file
	// this run would have created does not linger.
	out := filepath.Join(dir, "p.jsonl")
	write(t, filepath.Join(dir, "p.review.txt"), "someone's notes\n")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"import", "-format", "wealthsimple", "-map", mp, "-out", out, csv}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("events file left behind: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "p.review.txt")); string(b) != "someone's notes\n" {
		t.Error("an existing report was replaced")
	}

	// Success writes both.
	out2 := filepath.Join(dir, "q.jsonl")
	mustRun(t, "import", "-format", "wealthsimple", "-map", mp, "-out", out2, csv)
	for _, p := range []string{out2, filepath.Join(dir, "q.review.txt")} {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}
}

func TestImportArguments(t *testing.T) {
	fixture := importerFixture("wealthsimple", "testdata", "IW-02-effective-at")
	csv, mp := filepath.Join(fixture, "activities.csv"), filepath.Join(fixture, "map.txt")
	existing := write(t, filepath.Join(t.TempDir(), "p.jsonl"), "edited by hand\n")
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
