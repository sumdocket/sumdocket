package fx

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
)

func day(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func read(t *testing.T, name, body string) *File {
	t.Helper()
	f, err := Read(name, strings.NewReader(body))
	if err != nil {
		t.Fatalf("Read(%s): %v", name, err)
	}
	return f
}

func table(t *testing.T, files ...*File) *Table {
	t.Helper()
	tb, err := Merge(files...)
	if err != nil {
		t.Fatalf("Merge: %v", err)
	}
	return tb
}

// valet builds a Valet observations document. rows are "date SERIES=value ...".
func valet(series []string, rows ...string) string {
	var b strings.Builder
	b.WriteString(`{"terms":{"url":"https://www.bankofcanada.ca/terms/"},"seriesDetail":{`)
	for i, s := range series {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`"` + s + `":{"label":"x","description":"x","dimension":{"key":"d","name":"Date"}}`)
	}
	b.WriteString(`},"observations":[`)
	for i, r := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		fields := strings.Fields(r)
		b.WriteString(`{"d":"` + fields[0] + `"`)
		for _, f := range fields[1:] {
			k, v, _ := strings.Cut(f, "=")
			b.WriteString(`,"` + k + `":{"v":"` + v + `"}`)
		}
		b.WriteString("}")
	}
	b.WriteString("]}")
	return b.String()
}

// The real ten-day download (decision 0031): exact days, weekends from the
// closest preceding day, and both ends of the coverage refused.
func TestRealValetFile(t *testing.T) {
	const path = "testdata/valet-fxusdcad-2025-01-02-to-15.json"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f := read(t, path, string(raw))
	sum := sha256.Sum256(raw)
	if f.SHA256 != hex.EncodeToString(sum[:]) {
		t.Errorf("SHA256 = %s, want the hash of the file's bytes", f.SHA256)
	}
	tb := table(t, f)

	got, err := tb.Rate("USD", day(t, "2025-01-06"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Rate.String() != "1.4348" || got.Preceding || got.Series != "FXUSDCAD" || got.File != path || got.SHA256 != f.SHA256 {
		t.Errorf("2025-01-06: %+v", got)
	}

	sat, err := tb.Rate("USD", day(t, "2025-01-04"))
	if err != nil {
		t.Fatal(err)
	}
	if sat.Rate.String() != "1.4442" || !sat.Preceding || sat.ObservedDate != day(t, "2025-01-03") || sat.LegDate != day(t, "2025-01-04") {
		t.Errorf("Saturday 2025-01-04: %+v, want Friday's 1.4442", sat)
	}

	for _, d := range []string{"2025-01-01", "2025-01-16"} {
		if _, err := tb.Rate("USD", day(t, d)); !cite.IsCode(err, cite.ErrRateNotCovered) {
			t.Errorf("%s: err = %v, want %s", d, err, cite.ErrRateNotCovered)
		}
	}
	if _, err := tb.Rate("EUR", day(t, "2025-01-06")); !cite.IsCode(err, cite.ErrSeriesMissing) {
		t.Errorf("EUR: err = %v, want %s", err, cite.ErrSeriesMissing)
	}
}

func TestReadRefusesMalformedFiles(t *testing.T) {
	usd := []string{"FXUSDCAD"}
	for name, body := range map[string]string{
		"not JSON":              `{"seriesDetail":`,
		"no seriesDetail":       `{"observations":[]}`,
		"no observations":       `{"seriesDetail":{"FXUSDCAD":{}}}`,
		"no FX series":          valet([]string{"V39079"}, "2025-01-02 V39079=2.25"),
		"bad date":              valet(usd, "2025-13-02 FXUSDCAD=1.4"),
		"missing date":          strings.Replace(valet(usd, "2025-01-02 FXUSDCAD=1.4"), `"d":"2025-01-02",`, ``, 1),
		"duplicate date":        valet(usd, "2025-01-02 FXUSDCAD=1.4", "2025-01-02 FXUSDCAD=1.4"),
		"descending dates":      valet(usd, "2025-01-03 FXUSDCAD=1.4", "2025-01-02 FXUSDCAD=1.4"),
		"non-numeric value":     valet(usd, "2025-01-02 FXUSDCAD=abc"),
		"empty value":           strings.Replace(valet(usd, "2025-01-02 FXUSDCAD=1"), `"v":"1"`, `"v":""`, 1),
		"zero value":            valet(usd, "2025-01-02 FXUSDCAD=0.0000"),
		"negative value":        valet(usd, "2025-01-02 FXUSDCAD=-1.4"),
		"nine decimal places":   valet(usd, "2025-01-02 FXUSDCAD=1.123456789"),
		"value is not a string": strings.Replace(valet(usd, "2025-01-02 FXUSDCAD=1"), `"v":"1"`, `"v":1`, 1),
	} {
		if _, err := Read(name, strings.NewReader(body)); !cite.IsCode(err, cite.ErrRatesFileInvalid) {
			t.Errorf("%s: err = %v, want %s", name, err, cite.ErrRatesFileInvalid)
		}
	}
}

// A newest-first download is refused with the way to fix it.
func TestReadExplainsDescendingOrder(t *testing.T) {
	_, err := Read("desc.json", strings.NewReader(valet([]string{"FXUSDCAD"}, "2025-01-03 FXUSDCAD=1.4", "2025-01-02 FXUSDCAD=1.4")))
	if err == nil || !strings.Contains(err.Error(), "order_dir") {
		t.Errorf("err = %v, want a hint about order_dir", err)
	}
}

// A group file: other series are ignored, and a row without a series key is
// no observation for that series (plan §1.2 rules 1 and 4).
func TestGroupFile(t *testing.T) {
	f := read(t, "group.json", valet([]string{"FXUSDCAD", "FXEURCAD", "V39079"},
		"2025-01-02 FXUSDCAD=1.4418 FXEURCAD=1.4923 V39079=3.25",
		"2025-01-03 FXUSDCAD=1.4442",
		"2025-01-06 FXUSDCAD=1.4348 FXEURCAD=1.495567"))
	tb := table(t, f)
	eur, err := tb.Rate("EUR", day(t, "2025-01-03"))
	if err != nil {
		t.Fatal(err)
	}
	if eur.Rate.String() != "1.4923" || !eur.Preceding {
		t.Errorf("EUR 2025-01-03: %+v, want 1.4923 from 2025-01-02", eur)
	}
	six, err := tb.Rate("EUR", day(t, "2025-01-06"))
	if err != nil || six.Rate.String() != "1.495567" {
		t.Errorf("EUR 2025-01-06: %+v, %v; want the 6-place value exactly as published", six, err)
	}
}

// Decision 0032: a gap of more than 10 calendar days between observations
// refuses; 10 days or fewer uses the closest preceding day.
func TestGapLimit(t *testing.T) {
	usd := []string{"FXUSDCAD"}
	ten := table(t, read(t, "ten.json", valet(usd, "2025-01-02 FXUSDCAD=1.40", "2025-01-12 FXUSDCAD=1.50")))
	if tr, err := ten.Rate("USD", day(t, "2025-01-11")); err != nil || tr.Rate.String() != "1.4" {
		t.Errorf("10-day gap: %+v, %v; want 1.4 from the preceding day", tr, err)
	}
	eleven := table(t, read(t, "eleven.json", valet(usd, "2025-01-02 FXUSDCAD=1.40", "2025-01-13 FXUSDCAD=1.50")))
	_, err := eleven.Rate("USD", day(t, "2025-01-08"))
	if !cite.IsCode(err, cite.ErrRateGap) || !strings.Contains(err.Error(), "not being quoted") {
		t.Errorf("11-day gap: err = %v, want %s saying the currency was not being quoted", err, cite.ErrRateGap)
	}
	if _, err := eleven.Rate("USD", day(t, "2025-01-13")); err != nil {
		t.Errorf("an observed day at the end of a long gap: %v", err)
	}
}

func TestMerge(t *testing.T) {
	usd := []string{"FXUSDCAD"}
	a := read(t, "a.json", valet(usd, "2025-01-02 FXUSDCAD=1.4418", "2025-01-03 FXUSDCAD=1.4442"))
	b := read(t, "b.json", valet(usd, "2025-01-03 FXUSDCAD=1.4442", "2025-01-06 FXUSDCAD=1.4348"))
	eur := read(t, "eur.json", valet([]string{"FXEURCAD"}, "2025-01-02 FXEURCAD=1.4923"))

	tb := table(t, a, b, eur)
	if tr, err := tb.Rate("USD", day(t, "2025-01-06")); err != nil || tr.File != "b.json" {
		t.Errorf("USD 2025-01-06: %+v, %v; want it from b.json", tr, err)
	}
	if tr, err := tb.Rate("USD", day(t, "2025-01-03")); err != nil || tr.File != "a.json" {
		t.Errorf("USD 2025-01-03: %+v, %v; an identical overlap keeps the first file", tr, err)
	}
	if _, err := tb.Rate("EUR", day(t, "2025-01-02")); err != nil {
		t.Errorf("EUR from a separate file: %v", err)
	}

	other := read(t, "other.json", valet(usd, "2025-01-03 FXUSDCAD=1.4443"))
	_, err := Merge(a, other)
	if !cite.IsCode(err, cite.ErrRateConflict) || !strings.Contains(err.Error(), "a.json") || !strings.Contains(err.Error(), "other.json") {
		t.Errorf("conflict: err = %v, want %s naming both files", err, cite.ErrRateConflict)
	}
}

// A computation with foreign amounts but no rates files is refused, not
// translated at some default.
func TestNilTable(t *testing.T) {
	var tb *Table
	if _, err := tb.Rate("USD", day(t, "2025-01-06")); !cite.IsCode(err, cite.ErrSeriesMissing) {
		t.Errorf("err = %v, want %s", err, cite.ErrSeriesMissing)
	}
}

func TestCoverage(t *testing.T) {
	f := read(t, "group.json", valet([]string{"FXUSDCAD", "FXEURCAD"},
		"2025-01-02 FXUSDCAD=1.4418 FXEURCAD=1.4923",
		"2025-01-03 FXUSDCAD=1.4442",
		"2025-01-06 FXUSDCAD=1.4348"))
	if got := f.Currencies(); !slices.Equal(got, []string{"EUR", "USD"}) {
		t.Errorf("Currencies() = %v, want [EUR USD]", got)
	}
	first, last, ok := f.Coverage("EUR")
	if !ok || first != day(t, "2025-01-02") || last != day(t, "2025-01-02") {
		t.Errorf("EUR coverage %s..%s %v", first, last, ok)
	}
	if _, _, ok := f.Coverage("JPY"); ok {
		t.Error("JPY: ok, want no coverage")
	}
}
