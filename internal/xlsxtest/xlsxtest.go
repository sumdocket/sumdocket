// Package xlsxtest builds small .xlsx workbooks for tests from plain-text
// tables, so that fixtures stay reviewable text (slice E plan §6).
package xlsxtest

import (
	"archive/zip"
	"bytes"
	"fmt"
	"html"
	"strconv"
	"strings"
)

// FromTSV builds a one-sheet workbook from tab-separated lines, the first
// being the header. Every cell is a shared string, as in Questrade's
// exports, except a cell written "=n:<text>", which becomes a numeric cell
// holding <text>. A line "#" starts a comment and is dropped; a line with a
// leading "@<n> " is placed at sheet row n (rows must increase; a
// malformed number is ignored).
func FromTSV(tsv string) []byte {
	var shared []string
	index := map[string]int{}
	var sheet strings.Builder
	row := 0
	for _, line := range strings.Split(strings.TrimRight(tsv, "\n"), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		row++
		if rest, ok := strings.CutPrefix(line, "@"); ok {
			num, cells, _ := strings.Cut(rest, " ")
			if n, err := strconv.Atoi(num); err == nil {
				row = n
			}
			line = cells
		}
		fmt.Fprintf(&sheet, `<row r="%d">`, row)
		for i, cell := range strings.Split(line, "\t") {
			ref := fmt.Sprintf("%s%d", column(i), row)
			if num, ok := strings.CutPrefix(cell, "=n:"); ok {
				fmt.Fprintf(&sheet, `<c r="%s"><v>%s</v></c>`, ref, html.EscapeString(num))
				continue
			}
			if cell == "" {
				continue
			}
			k, seen := index[cell]
			if !seen {
				k = len(shared)
				index[cell] = k
				shared = append(shared, cell)
			}
			fmt.Fprintf(&sheet, `<c r="%s" t="s"><v>%d</v></c>`, ref, k)
		}
		sheet.WriteString(`</row>`)
	}
	var sst strings.Builder
	for _, s := range shared {
		fmt.Fprintf(&sst, `<si><t xml:space="preserve">%s</t></si>`, html.EscapeString(s))
	}
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	parts := [][2]string{
		{"xl/workbook.xml", `<workbook ` + ns + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Activities" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
		{"xl/worksheets/sheet1.xml", `<worksheet ` + ns + `><sheetData>` + sheet.String() + `</sheetData></worksheet>`},
		{"xl/sharedStrings.xml", `<sst ` + ns + `>` + sst.String() + `</sst>`},
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, p := range parts {
		w, err := z.Create(p[0])
		if err == nil {
			_, err = w.Write([]byte(p[1]))
		}
		if err != nil {
			panic(err) // writing to memory cannot fail
		}
	}
	if err := z.Close(); err != nil {
		panic(err)
	}
	return b.Bytes()
}

func column(i int) string {
	name := ""
	for c := i + 1; c > 0; c = (c - 1) / 26 {
		name = string(rune('A'+(c-1)%26)) + name
	}
	return name
}
