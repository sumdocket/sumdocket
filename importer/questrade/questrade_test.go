package questrade

import (
	"bytes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/importer/internal/xlsxtest"
)

// A fixed file identity keeps the goldens independent of how the zip
// library compresses the generated workbook.
var file = importer.File{Name: "Activities.xlsx", SHA256: strings.Repeat("0", 64)}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Each testdata directory holds a plain-text export (activities.tsv), a map
// file, and the expected proposed events and review report.
func TestFixtures(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("testdata", "IQ-*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			m, err := importer.ParseMap(strings.NewReader(read(t, dir, "map.txt")))
			if err != nil {
				t.Fatal(err)
			}
			p, err := Import(file, xlsxtest.FromTSV(read(t, dir, "activities.tsv")), m)
			if err != nil {
				t.Fatal(err)
			}
			var ev, rep bytes.Buffer
			if err := p.WriteEvents(&ev); err != nil {
				t.Fatal(err)
			}
			if err := p.WriteReport(&rep); err != nil {
				t.Fatal(err)
			}
			if want := read(t, dir, "events.jsonl"); ev.String() != want {
				t.Errorf("events differ:\n--- got ---\n%s--- want ---\n%s", ev.String(), want)
			}
			if want := read(t, dir, "report.txt"); rep.String() != want {
				t.Errorf("report differs:\n--- got ---\n%s--- want ---\n%s", rep.String(), want)
			}
		})
	}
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

// checkProposal fails unless every proposed event is one load accepts.
func checkProposal(t *testing.T, p *importer.Proposal) {
	t.Helper()
	var b bytes.Buffer
	if err := p.WriteEvents(&b); err != nil {
		t.Fatal(err)
	}
	if _, err := eventfile.ReadAll(&b); err != nil {
		t.Fatalf("proposed events do not load: %v", err)
	}
}

// fuzzMap maps the fixtures' accounts and symbols.
const fuzzMap = "account 11112222: A1\naccount 22223333: B1\nsecurity XEQT.TO: S1\nsecurity VTI: S2\nsecurity Z491275: S2\n"

// Deterministic mutations of every fixture: no input may panic, and every
// proposed event must load. (A complement to FuzzImport that runs in CI.)
func TestMutations(t *testing.T) {
	m, err := importer.ParseMap(strings.NewReader(fuzzMap))
	if err != nil {
		t.Fatal(err)
	}
	dirs, _ := filepath.Glob(filepath.Join("testdata", "IQ-*"))
	rng := rand.New(rand.NewPCG(1, 2))
	const alphabet = "\t\n@-.0123456789=n:ABDIVXFTRESL "
	for _, dir := range dirs {
		seed := []byte(read(t, dir, "activities.tsv"))
		for range 1000 {
			s := slices.Clone(seed)
			for range 1 + rng.IntN(6) {
				i := rng.IntN(len(s))
				switch rng.IntN(3) {
				case 0:
					s[i] = alphabet[rng.IntN(len(alphabet))]
				case 1:
					s = slices.Delete(s, i, i+1)
				default:
					s = slices.Insert(s, i, alphabet[rng.IntN(len(alphabet))])
				}
			}
			p, err := Import(file, xlsxtest.FromTSV(string(s)), m)
			if err == nil {
				checkProposal(t, p)
			}
		}
	}
}

func FuzzImport(f *testing.F) {
	for _, dir := range []string{"IQ-01-trades-and-dividends", "IQ-02-documented-actions", "IQ-03-row-problems"} {
		b, err := os.ReadFile(filepath.Join("testdata", dir, "activities.tsv"))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(b))
	}
	m, err := importer.ParseMap(strings.NewReader(fuzzMap))
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, tsv string) {
		if p, err := Import(file, xlsxtest.FromTSV(tsv), m); err == nil {
			checkProposal(t, p)
		}
	})
}
