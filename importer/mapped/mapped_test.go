package mapped

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/importer/internal/golden"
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
