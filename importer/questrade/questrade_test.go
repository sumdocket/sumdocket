package questrade

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/importer/internal/golden"
	"github.com/sumdocket/sumdocket/importer/internal/xlsxtest"
)

// A fixed file identity keeps the goldens independent of how the zip
// library compresses the generated workbook.
var file = importer.File{Name: "Activities.xlsx", SHA256: strings.Repeat("0", 64)}

// Each testdata directory holds a plain-text export (activities.tsv) built
// into a workbook here, a map file, and the expected events and report.
func TestFixtures(t *testing.T) {
	golden.Run(t, filepath.Join("testdata", "IQ-*"), func(dir string, m *importer.Map) (*importer.Proposal, error) {
		return Import(file, xlsxtest.FromTSV(golden.Read(t, dir, "activities.tsv")), m)
	})
}

const headerTSV = "Transaction Date\tSettlement Date\tAction\tSymbol\tDescription\tQuantity\tPrice\tGross Amount\tCommission\tNet Amount\tCurrency\tAccount #\tActivity Type\tAccount Type"

// An unknown layout refuses the whole file and proposes nothing (decision
// 0040 point 2).
func TestWholeFileRefusals(t *testing.T) {
	m, _ := importer.ParseMap(strings.NewReader(""))
	cases := map[string][]byte{
		"not a workbook":  []byte("Transaction Date,Settlement Date\n"),
		"empty sheet":     xlsxtest.FromTSV("#\n"),
		"missing column":  xlsxtest.FromTSV(strings.Replace(headerTSV, "\tAccount Type", "", 1) + "\n"),
		"renamed column":  xlsxtest.FromTSV(strings.Replace(headerTSV, "Net Amount", "Net", 1) + "\n"),
		"extra column":    xlsxtest.FromTSV(headerTSV + "\tNotes\n"),
		"columns swapped": xlsxtest.FromTSV(strings.Replace(headerTSV, "Price\tGross Amount", "Gross Amount\tPrice", 1) + "\n"),
	}
	for name, data := range cases {
		if p, err := Import(file, data, m); err == nil {
			t.Errorf("%s: accepted, proposal %+v", name, p)
		}
	}
}

const fuzzMap = "account 11112222: A1\naccount 22223333: B1\nsecurity XEQT.TO: S1\nsecurity VTI: S2\nsecurity Z491275: S2\n"

// Deterministic corruptions of every fixture: no input may panic, and every
// proposed event must load. It runs in CI; FuzzImport explores further.
func TestMutations(t *testing.T) {
	m, err := importer.ParseMap(strings.NewReader(fuzzMap))
	if err != nil {
		t.Fatal(err)
	}
	dirs, _ := filepath.Glob(filepath.Join("testdata", "IQ-*"))
	for _, dir := range dirs {
		for _, s := range golden.Mutate([]byte(golden.Read(t, dir, "activities.tsv")), 1000, "\t\n@-.0123456789=n:ABDIVXFTRESL ") {
			if p, err := Import(file, xlsxtest.FromTSV(string(s)), m); err == nil {
				golden.CheckLoads(t, p)
			}
		}
	}
}

func FuzzImport(f *testing.F) {
	dirs, _ := filepath.Glob(filepath.Join("testdata", "IQ-*"))
	for _, dir := range dirs {
		f.Add(golden.Read(f, dir, "activities.tsv"))
	}
	m, err := importer.ParseMap(strings.NewReader(fuzzMap))
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, tsv string) {
		if p, err := Import(file, xlsxtest.FromTSV(tsv), m); err == nil {
			golden.CheckLoads(t, p)
		}
	})
}
