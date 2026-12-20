package mapped

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/importer/internal/golden"
	"github.com/sumdocket/sumdocket/money"
)

var file = importer.File{Name: "activities.csv", SHA256: strings.Repeat("0", 64)}

func mustSchema(t testing.TB, s string) *Schema {
	t.Helper()
	sc, err := ParseSchema(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func TestFixtures(t *testing.T) {
	golden.Run(t, filepath.Join("testdata", "IM-*"), func(dir string, m *importer.Map) (*importer.Proposal, error) {
		s := mustSchema(t, golden.Read(t, dir, "schema.txt"))
		return Import(file, []byte(golden.Read(t, dir, "activities.csv")), s, m)
	})
}

const minimal = "schema: s\ndate-column: D\ndate-format: 2006-01-02\naction-column: A\naction B: buy\n" +
	"account-column: Acct\nsymbol-column: Sym\nquantity-column: Q\namount-column: Amt\ncurrency-column: C\n"

func TestSchemaErrors(t *testing.T) {
	cases := map[string]string{
		"no colon":         minimal + "oops\n",
		"unknown key":      minimal + "price-column: P\n",
		"duplicate key":    minimal + "symbol-column: X\n",
		"bad action":       minimal + "action C: dividend\n",
		"empty value":      minimal + "commission-column:\n",
		"missing required": strings.Replace(minimal, "amount-column: Amt\n", "", 1),
		"missing format":   strings.Replace(minimal, "date-format: 2006-01-02\n", "", 1),
		"no actions":       strings.Replace(minimal, "action B: buy\n", "", 1),
	}
	for name, in := range cases {
		if _, err := ParseSchema(strings.NewReader(in)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := ParseSchema(strings.NewReader(minimal)); err != nil {
		t.Errorf("minimal schema refused: %v", err)
	}
}

func TestWholeFileRefusals(t *testing.T) {
	s := mustSchema(t, minimal)
	m, _ := importer.ParseMap(strings.NewReader(""))
	cases := map[string]string{
		"empty":            "",
		"missing column":   "D,A,Acct,Sym,Q,Amt\n",
		"duplicate column": "D,A,Acct,Sym,Q,Amt,C,C\n",
	}
	for name, in := range cases {
		if _, err := Import(file, []byte(in), s, m); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestMutations(t *testing.T) {
	dir := filepath.Join("testdata", "IM-01-schema")
	s := mustSchema(t, golden.Read(t, dir, "schema.txt"))
	m, err := importer.ParseMap(strings.NewReader(golden.Read(t, dir, "map.txt")))
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range golden.Mutate([]byte(golden.Read(t, dir, "activities.csv")), 2000, ",\n\"-./0123456789BSXDACV ") {
		if p, err := Import(file, in, s, m); err == nil {
			golden.CheckLoads(t, p)
		}
	}
}

func TestFormatSchemaErrors(t *testing.T) {
	cases := map[string]string{
		"unknown delimiter":     minimal + "delimiter: pipe\n",
		"unknown number format": minimal + "number-format: 1'234.56\n",
		"header row zero":       minimal + "header-row: 0\n",
		"header row text":       minimal + "header-row: third\n",
		"symbol with a digit":   minimal + "currency-symbol: $1\n",
		"symbol with a comma":   minimal + "currency-symbol: ,\n",
		"symbol with a minus":   minimal + "currency-symbol: -\n",
	}
	for name, in := range cases {
		if _, err := ParseSchema(strings.NewReader(in)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for _, ok := range []string{"delimiter: comma\n", "delimiter: semicolon\n", "delimiter: tab\n",
		"number-format: 1234.56\n", "number-format: 1,234.56\n", "number-format: 1 234,56\n",
		"number-format: 1.234,56\n", "number-format: 1234,56\n", "header-row: 4\n", "currency-symbol: US$\n"} {
		if _, err := ParseSchema(strings.NewReader(minimal + ok)); err != nil {
			t.Errorf("%q refused: %v", ok, err)
		}
	}
}

func TestNumberFormats(t *testing.T) {
	nbsp, narrow := "\u00a0", "\u202f"
	cases := []struct {
		format, symbol, in, want string // want "" means refused
	}{
		{"1234.56", "", "1234.56", "1234.56"},
		{"1234.56", "", "-1234.56", "1234.56"},
		{"1234.56", "", "1,234.56", ""}, // the default is unchanged (decision 0044)
		{"1234.56", "", "$12.00", ""},
		{"1,234.56", "", "1,234,567.8", "1234567.8"},
		{"1,234.56", "", "1234.5", "1234.5"},
		{"1,234.56", "", "12,34.5", ""},
		{"1,234.56", "", "1,234,56", ""},
		{"1,234.56", "", "1234,56", ""},
		{"1 234,56", "", "1 234,56", "1234.56"},
		{"1 234,56", "", "1" + nbsp + "234,56", "1234.56"},
		{"1 234,56", "", "1" + narrow + "234,56", "1234.56"},
		{"1 234,56", "", "1234.56", ""},
		{"1.234,56", "", "1.234.567,8", "1234567.8"},
		{"1.234,56", "", "1,5", "1.5"},
		{"1.234,56", "", "1.5", ""},
		{"1234,56", "", "1234,56", "1234.56"},
		{"1234,56", "", "1 234,56", ""},
		{"1,234.56", "$", "$1,234.56", "1234.56"},
		{"1,234.56", "$", "-$1,234.56", "1234.56"},
		{"1,234.56", "$", "$-1,234.56", "1234.56"},
		{"1,234.56", "$", "1,234.56", "1234.56"},
		{"1 234,56", "$", "1 234,56 $", "1234.56"},
		{"1 234,56", "$", "1 234,56$", "1234.56"},
		{"1,234.56", "$", "$$1.00", ""},
		{"1,234.56", "$", "€1.00", ""},
		{"1,234.56", "$", "$", ""},
		{"1,234.56", "", "", ""},
		{"1,234.56", "", "1.123456789", ""}, // the 8-place limit still holds
	}
	for _, c := range cases {
		got := ""
		if plain, ok := normalize(c.in, c.format, c.symbol); ok {
			if a, err := money.ParseAmount(plain); err == nil {
				got = a.String()
			}
		}
		if got != c.want {
			t.Errorf("normalize(%q, %s, %q) = %q, want %q", c.in, c.format, c.symbol, got, c.want)
		}
	}
}

func TestTabsAndHeaderRow(t *testing.T) {
	s := mustSchema(t, minimal+"delimiter: tab\nheader-row: 2\n")
	m, err := importer.ParseMap(strings.NewReader("account X: A1\nsecurity ABC: S1\n"))
	if err != nil {
		t.Fatal(err)
	}
	in := "Activity export\nD\tA\tAcct\tSym\tQ\tAmt\tC\n2025-01-02\tB\tX\tABC\t3\t30.00\tCAD\n"
	p, err := Import(file, []byte(in), s, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Events) != 1 || p.Events[0].Origin().Row != 3 {
		t.Fatalf("want one event from file line 3, got %d events, flags %v", len(p.Events), p.Flags)
	}
	if _, err := Import(file, []byte("only a title\n"), s, m); err == nil {
		t.Error("a file shorter than its header row was accepted")
	}
}

func TestFormatMutations(t *testing.T) {
	for _, name := range []string{"IM-02-formats", "IM-03-net-and-times"} {
		dir := filepath.Join("testdata", name)
		s := mustSchema(t, golden.Read(t, dir, "schema.txt"))
		m, err := importer.ParseMap(strings.NewReader(golden.Read(t, dir, "map.txt")))
		if err != nil {
			t.Fatal(err)
		}
		for _, in := range golden.Mutate([]byte(golden.Read(t, dir, "activities.csv")), 2000, ";,\n\"-.:0123456789 $ABSV") {
			if p, err := Import(file, in, s, m); err == nil {
				golden.CheckLoads(t, p)
			}
		}
	}
}

func TestColonsInSchemaValues(t *testing.T) {
	s := mustSchema(t, "schema: v1:2\ndate-column: Time: UTC\ndate-format: 2006-01-02 15:04\n"+
		"action-column: A\naction Buy: Sell: buy\naccount-column: Acct\nsymbol-column: Sym\n"+
		"quantity-column: Q\namount-column: Amt\ncurrency-column: C\n")
	if s.Name != "v1:2" || s.format != "2006-01-02 15:04" || s.columns["date-column"] != "Time: UTC" {
		t.Errorf("fixed keys split at the first colon: got %q, %q, %q", s.Name, s.format, s.columns["date-column"])
	}
	if s.actions["Buy: Sell"] != "buy" {
		t.Errorf("an action value keeps its colon: got %v", s.actions)
	}
}

func TestNetWithoutCommission(t *testing.T) {
	s := mustSchema(t, minimal+"net-amount-column: N\n")
	m, err := importer.ParseMap(strings.NewReader("account X: A1\nsecurity ABC: S1\n"))
	if err != nil {
		t.Fatal(err)
	}
	in := "D,A,Acct,Sym,Q,Amt,N,C\n2025-01-02,B,X,ABC,3,30.00,30,CAD\n2025-01-03,B,X,ABC,3,30.00,31.00,CAD\n"
	p, err := Import(file, []byte(in), s, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Events) != 1 || len(p.Flags) != 1 {
		t.Fatalf("want one event and one flag, got %d events and flags %v", len(p.Events), p.Flags)
	}
}
