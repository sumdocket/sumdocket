package xlsx

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// book builds an .xlsx in memory from file name -> contents.
func book(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, body := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`

func standard(sheet string, extra map[string]string) map[string]string {
	f := map[string]string{
		"xl/workbook.xml": `<?xml version="1.0"?><workbook ` + ns + `><sheets>` +
			`<sheet name="Activities" sheetId="1" r:id="rId7"/><sheet name="Other" sheetId="2" r:id="rId8"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId8" Type="x/worksheet" Target="worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId7" Type="x/worksheet" Target="/xl/worksheets/sheet2.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml": `<worksheet ` + ns + `><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>wrong sheet</t></is></c></row></sheetData></worksheet>`,
		"xl/worksheets/sheet2.xml": `<?xml version="1.0"?><worksheet ` + ns + `><sheetData>` + sheet + `</sheetData></worksheet>`,
		"xl/sharedStrings.xml": `<?xml version="1.0"?><sst ` + ns + ` count="3" uniqueCount="3">` +
			`<si><t>Transaction Date</t></si>` +
			`<si><r><t>Gross </t></r><r><rPr><b/></rPr><t>Amount</t></r></si>` +
			`<si><t xml:space="preserve"> -56.07 </t><rPh sb="0" eb="1"><t>phonetic</t></rPh></si></sst>`,
	}
	for k, v := range extra {
		f[k] = v
	}
	return f
}

func TestReadFirstSheet(t *testing.T) {
	sheet := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="C1" t="s"><v>1</v></c></row>` +
		`<row r="3"><c r="A3" t="s"><v>2</v></c><c r="B3"><v>98765432</v></c><c r="C3" t="str"><f>A1</f><v>calc</v></c>` +
		`<c r="D3" t="inlineStr"><is><r><t>in</t></r><r><t>line</t></r></is></c><c r="E3" t="b"><v>1</v></c><c r="F3" s="2"/></row>` +
		`<row><c><v>1.5</v></c><c t="e"><v>#N/A</v></c></row>`
	rows, err := Read(book(t, standard(sheet, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Num != 1 || rows[1].Num != 3 || rows[2].Num != 4 {
		t.Fatalf("row numbers: %+v", rows)
	}
	want := [][]Cell{
		{{"Transaction Date", Text}, {"", Empty}, {"Gross Amount", Text}},
		{{" -56.07 ", Text}, {"98765432", Number}, {"calc", Text}, {"inline", Text}, {"1", Bool}, {"", Empty}},
		{{"1.5", Number}, {"#N/A", Error}},
	}
	for i, r := range rows {
		w := want[i]
		for len(w) > 0 && w[len(w)-1].Kind == Empty {
			w = w[:len(w)-1] // trailing empty cells are not part of the width
		}
		if r.Width() != len(w) {
			t.Fatalf("row %d: width %d, want %d", r.Num, r.Width(), len(w))
		}
		for j := range w {
			if c := r.Cell(j); c != w[j] {
				t.Errorf("row %d col %d: got %+v, want %+v", r.Num, j, c, w[j])
			}
		}
	}
}

func TestNoSharedStrings(t *testing.T) {
	files := standard(`<row r="1"><c r="A1" t="inlineStr"><is><t>x</t></is></c></row>`, nil)
	delete(files, "xl/sharedStrings.xml")
	rows, err := Read(book(t, files))
	if err != nil || len(rows) != 1 || rows[0].Cell(0).Text != "x" {
		t.Fatalf("rows %+v err %v", rows, err)
	}
}

func TestReadErrors(t *testing.T) {
	cases := map[string][]byte{
		"not a zip":          []byte("plain text"),
		"no workbook":        book(t, map[string]string{"x.xml": "<x/>"}),
		"no sheets":          book(t, standard("", map[string]string{"xl/workbook.xml": `<workbook ` + ns + `><sheets/></workbook>`})),
		"missing rel":        book(t, standard("", map[string]string{"xl/_rels/workbook.xml.rels": `<Relationships/>`})),
		"missing sheet":      book(t, standard("", map[string]string{"xl/worksheets/sheet2.xml": ""})),
		"bad shared index":   book(t, standard(`<row r="1"><c r="A1" t="s"><v>9</v></c></row>`, nil)),
		"bad cell ref":       book(t, standard(`<row r="1"><c r="1A"><v>1</v></c></row>`, nil)),
		"column too far":     book(t, standard(`<row r="1"><c r="ZZZZ1"><v>1</v></c></row>`, nil)),
		"cells out of order": book(t, standard(`<row r="1"><c r="B1"><v>1</v></c><c r="A1"><v>2</v></c></row>`, nil)),
		"rows out of order":  book(t, standard(`<row r="2"/><row r="1"/>`, nil)),
		"unknown cell type":  book(t, standard(`<row r="1"><c r="A1" t="d"><v>2025-01-01</v></c></row>`, nil)),
		"bad xml":            book(t, standard(`<row r="1"><c>`, nil)),
	}
	delete(cases, "missing sheet")
	files := standard("", nil)
	delete(files, "xl/worksheets/sheet2.xml")
	cases["missing sheet"] = book(t, files)
	for name, data := range cases {
		if _, err := Read(data); err == nil || !strings.HasPrefix(err.Error(), "xlsx: ") {
			t.Errorf("%s: err = %v, want an xlsx error", name, err)
		}
	}
}

// An entry that inflates past the limit is refused, whatever its header
// claims.
func TestSizeLimit(t *testing.T) {
	big := `<row r="1"><c r="A1" t="inlineStr"><is><t>` + strings.Repeat("a", maxEntry) + `</t></is></c></row>`
	if _, err := Read(book(t, standard(big, nil))); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Errorf("err = %v, want a size error", err)
	}
}

// A cell in the last column is one stored cell, not 16,384: a hostile file
// cannot amplify memory by padding rows (review finding, PR #7).
func TestFarColumnIsSparse(t *testing.T) {
	var sheet strings.Builder
	for r := 1; r <= 1000; r++ {
		fmt.Fprintf(&sheet, `<row r="%d"><c r="A%d"><v>1</v></c><c r="XFD%d"><v>2</v></c></row>`, r, r, r)
	}
	rows, err := Read(book(t, standard(sheet.String(), nil)))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1000 {
		t.Fatalf("got %d rows, want 1000", len(rows))
	}
	r := rows[999]
	if r.Width() != maxColumns || len(r.cells) != 2 || r.Cell(maxColumns-1).Text != "2" || r.Cell(5).Kind != Empty {
		t.Errorf("last row width %d, stored %d", r.Width(), len(r.cells))
	}
}

// Corrupted sheet XML (not just corrupted tables) never panics, and no row
// stores more cells than the XML has <c> elements.
func TestCorruptSheetXML(t *testing.T) {
	sheet := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="C1" t="s"><v>1</v></c></row>` +
		`<row r="3"><c r="A3" t="inlineStr"><is><t>x</t></is></c><c r="B3"><v>9</v></c><c r="D3" t="str"><v>y</v></c></row>`
	x := uint64(7)
	next := func(k int) int { x ^= x << 13; x ^= x >> 7; x ^= x << 17; return int(x % uint64(k)) }
	const alphabet = `<>/"=crtvisABCDXF0123456789 `
	for range 3000 {
		b := []byte(sheet)
		for range 1 + next(4) {
			i := next(len(b))
			b[i] = alphabet[next(len(alphabet))]
		}
		rows, err := Read(book(t, standard(string(b), nil)))
		if err != nil {
			continue
		}
		cs := strings.Count(string(b), "<c")
		for _, r := range rows {
			if len(r.cells) > cs {
				t.Fatalf("row %d stores %d cells from %d <c> elements", r.Num, len(r.cells), cs)
			}
		}
	}
}
