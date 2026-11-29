package importer

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/money"
)

const sampleMap = `# accounts
account 11112222: A1
account 11113333: registered   # TFSA
security ANIE: S1
security Z491275: S1
`

func mustMap(t *testing.T, s string) *Map {
	t.Helper()
	m, err := ParseMap(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestParseMap(t *testing.T) {
	m := mustMap(t, sampleMap)
	if m.accounts["11112222"] != "A1" || !m.registered["11113333"] || m.securities["Z491275"] != "S1" {
		t.Errorf("map decoded wrong: %+v", m)
	}
}

func TestParseMapErrors(t *testing.T) {
	cases := map[string]string{
		"no colon":          "account 1 A1\n",
		"unknown word":      "broker 1: A1\n",
		"spaces in key":     "account 1 2: A1\n",
		"empty value":       "account 1: \n",
		"bad id":            "account 1: A 1\n",
		"duplicate account": "account 1: A1\naccount 1: A2\n",
		"duplicate symbol":  "security X: S1\nsecurity X: S2\n",
		"registered symbol": "security X: registered\n",
	}
	for name, in := range cases {
		_, err := ParseMap(strings.NewReader("# header\n" + in))
		if err == nil || !strings.Contains(err.Error(), "map line ") {
			t.Errorf("%s: err = %v, want an error naming the map line", name, err)
		}
	}
}

func newProposal() *Proposal {
	return NewProposal(NewFile("dir/Activities.xlsx", []byte("x")))
}

func TestNewFileNamesAndHashes(t *testing.T) {
	f := NewFile(filepath.Join("a", "b.csv"), []byte("abc"))
	if f.Name != "b.csv" || f.SHA256 != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Errorf("NewFile = %+v", f)
	}
}

func TestAccountAndSecurityResolution(t *testing.T) {
	m := mustMap(t, sampleMap)
	p := newProposal()
	if id, ok := p.Account(m, 2, "11112222"); !ok || id != "A1" {
		t.Errorf("known account: %q %v", id, ok)
	}
	if _, ok := p.Account(m, 3, "11113333"); ok {
		t.Error("registered account resolved")
	}
	if _, ok := p.Account(m, 4, "99999999"); ok {
		t.Error("unknown account resolved")
	}
	if _, ok := p.Security(m, 5, "XYZ"); ok {
		t.Error("unknown symbol resolved")
	}
	if p.Skipped["registered account"] != 1 || len(p.Flags) != 2 {
		t.Errorf("skipped %v flags %v", p.Skipped, p.Flags)
	}
	if !p.missingAccounts["99999999"] || !p.missingSecurities["XYZ"] {
		t.Error("missing map lines not recorded")
	}
}

// Every row ends in exactly one state (decision 0040 point 2).
func TestRowSettledOnce(t *testing.T) {
	p := newProposal()
	p.Skip(2, "CON")
	defer func() {
		if recover() == nil {
			t.Error("settling a row twice did not panic")
		}
	}()
	p.Flag(2, "again")
}

func buy() event.Buy {
	d, _ := date.Parse("2025-02-03")
	q, _ := money.ParseQuantity("10")
	c, _ := money.ParseAmount("100")
	return event.Buy{Trade: event.Trade{Account: "A1", Security: "S1", TradeDate: d, SettlementDate: d,
		Quantity: q, Currency: "CAD"}, Cost: c}
}

func TestMapAttachesSource(t *testing.T) {
	p := newProposal()
	p.Map(buy(), 7, 8)
	got := p.Events[0].Origin()
	if got.File != "Activities.xlsx" || got.Row != 7 || got.SHA256 != p.File.SHA256 {
		t.Errorf("source = %+v", got)
	}
	if err := event.Check(p.Events[0]); err != nil {
		t.Error(err)
	}
	defer func() {
		if recover() == nil {
			t.Error("the paired row was not settled")
		}
	}()
	p.Skip(8, "FXT")
}

func TestNoteRequiresMappedRow(t *testing.T) {
	p := newProposal()
	defer func() {
		if recover() == nil {
			t.Error("a note on an unmapped row did not panic")
		}
	}()
	p.Note(3, "x")
}

func TestReportGolden(t *testing.T) {
	m := mustMap(t, sampleMap)
	p := newProposal()
	p.Map(buy(), 2)
	p.Unverified(2, "tsiemens/acb")
	p.Skip(3, "CON")
	p.Skip(4, "CON")
	p.Account(m, 5, "11113333")
	p.Account(m, 6, "99999999")
	p.Flag(7, "action %q is not one Sumdocket knows", "XYZ")
	p.Security(m, 8, "ZZZ")
	var b bytes.Buffer
	if err := p.WriteReport(&b); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "report.golden"))
	if err != nil {
		t.Fatal(err)
	}
	if b.String() != string(want) {
		t.Errorf("report differs from testdata/report.golden:\n%s", b.String())
	}
	var ev bytes.Buffer
	if err := p.WriteEvents(&ev); err != nil {
		t.Fatal(err)
	}
	wantEv := `{"kind":"buy","account":"A1","security":"S1","trade_date":"2025-02-03","settlement_date":"2025-02-03","quantity":"10","cost":"100","commission":"0","currency":"CAD","source":{"file":"Activities.xlsx","sha256":"` + p.File.SHA256 + `","row":2}}` + "\n"
	if ev.String() != wantEv {
		t.Errorf("events =\n%s\nwant\n%s", ev.String(), wantEv)
	}
}
