package wealthsimple

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/importer/internal/golden"
)

var file = importer.File{Name: "activities.csv", SHA256: strings.Repeat("0", 64)}

// Each testdata directory holds an export (activities.csv), a map file, and
// the expected events and report.
func TestFixtures(t *testing.T) {
	golden.Run(t, filepath.Join("testdata", "IW-*"), func(dir string, m *importer.Map) (*importer.Proposal, error) {
		return Import(file, []byte(golden.Read(t, dir, "activities.csv")), m)
	})
}

// An unknown layout refuses the whole file (decision 0040 point 2).
func TestWholeFileRefusals(t *testing.T) {
	m, _ := importer.ParseMap(strings.NewReader(""))
	orig := strings.Join(layouts[0].header, ",")
	cases := map[string]string{
		"empty":          "",
		"unknown header": "date,amount\n",
		"missing column": strings.Replace(orig, ",commission", "", 1) + "\n",
		"extra column":   orig + ",notes\n",
		"bad quoting":    orig + "\n2025-01-01,\"unterminated\n",
	}
	for name, in := range cases {
		if p, err := Import(file, []byte(in), m); err == nil {
			t.Errorf("%s: accepted, proposal %+v", name, p)
		}
	}
}

// A footer is only the export's last line; anywhere else it is a short row.
func TestFooterOnlyAtEnd(t *testing.T) {
	m, _ := importer.ParseMap(strings.NewReader(""))
	in := strings.Join(layouts[0].header, ",") + "\nAs of 2025-06-01\n2025-01-31,,X,TFSA,Interest,,,,,CAD,1,,,1\n"
	p, err := Import(file, []byte(in), m)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Flags) != 1 || p.Flags[0].Row != 2 || p.Skipped["Interest"] != 1 {
		t.Errorf("flags %+v skipped %v", p.Flags, p.Skipped)
	}
}

const fuzzMap = "account WS-NR-001: A1\naccount WS-NR-USD: A1\naccount SY12AB345CAD: A1\naccount SY12AB345USD: A1\nsecurity XEQT: S1\nsecurity XQZG: S1\nsecurity ZEDQ: S2\n"

// Deterministic corruptions of every fixture: no input may panic, and every
// proposed event must load.
func TestMutations(t *testing.T) {
	m, err := importer.ParseMap(strings.NewReader(fuzzMap))
	if err != nil {
		t.Fatal(err)
	}
	dirs, _ := filepath.Glob(filepath.Join("testdata", "IW-*"))
	for _, dir := range dirs {
		for _, s := range golden.Mutate([]byte(golden.Read(t, dir, "activities.csv")), 1000, ",\n\"-.0123456789ABDEIRSTUVXa ") {
			if p, err := Import(file, s, m); err == nil {
				golden.CheckLoads(t, p)
			}
		}
	}
}

func FuzzImport(f *testing.F) {
	dirs, _ := filepath.Glob(filepath.Join("testdata", "IW-*"))
	for _, dir := range dirs {
		f.Add([]byte(golden.Read(f, dir, "activities.csv")))
	}
	m, err := importer.ParseMap(strings.NewReader(fuzzMap))
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if p, err := Import(file, data, m); err == nil {
			golden.CheckLoads(t, p)
		}
	})
}
