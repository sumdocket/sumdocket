// Package xlsx reads the first worksheet of an Office Open XML workbook
// (.xlsx) as text, using only the standard library.
//
// It exists for broker exports, so it is deliberately small: no formulas
// are evaluated (a formula's cached result is used), no styles are applied,
// and dates are not interpreted. Every cell comes back as the exact text the
// file stores, with its kind, so a caller can refuse a number stored as a
// binary double instead of guessing at it (decision 0041).
package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
)

// Limits that keep a hostile file from exhausting memory.
const (
	maxEntry   = 64 << 20 // bytes of one inflated part
	maxColumns = 16384    // Excel's own limit (column XFD)
)

// Kind is what a cell holds.
type Kind int

// Cell kinds.
const (
	Empty  Kind = iota // no value
	Text               // a shared, inline or formula string
	Number             // a numeric cell: the stored decimal text of a binary double
	Bool               // "0" or "1"
	Error              // an error value such as "#N/A"
)

// Cell is one cell's stored text and kind.
type Cell struct {
	Text string
	Kind Kind
}

// Row is one worksheet row. Num is its 1-based row number in the sheet;
// rows with no values are absent, so numbers can skip. Only cells with a
// value are stored, so a cell in a far column costs one entry, not a
// padded row (memory stays proportional to the file).
type Row struct {
	Num   int
	cols  []int  // increasing column numbers (A is 0)
	cells []Cell // the value in each of cols
}

// Cell returns the cell in column col (A is 0), Empty when there is none.
func (r Row) Cell(col int) Cell {
	if i, ok := slices.BinarySearch(r.cols, col); ok {
		return r.cells[i]
	}
	return Cell{}
}

// Width is one past the last column holding a value.
func (r Row) Width() int {
	if len(r.cols) == 0 {
		return 0
	}
	return r.cols[len(r.cols)-1] + 1
}

// Read returns the rows of the workbook's first worksheet.
func Read(data []byte) ([]Row, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("xlsx: not a workbook: %w", err)
	}
	r := reader{files: map[string]*zip.File{}}
	for _, f := range z.File {
		r.files[f.Name] = f
	}
	sheet, err := r.firstSheet()
	if err != nil {
		return nil, err
	}
	shared, err := r.sharedStrings()
	if err != nil {
		return nil, err
	}
	var ws struct {
		Rows []struct {
			R     int `xml:"r,attr"`
			Cells []struct {
				R  string  `xml:"r,attr"`
				T  string  `xml:"t,attr"`
				V  *string `xml:"v"`
				Is *rich   `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := r.decode(sheet, &ws); err != nil {
		return nil, err
	}
	var rows []Row
	last := 0
	for _, xr := range ws.Rows {
		num := xr.R
		if num == 0 {
			num = last + 1
		}
		if num <= last {
			return nil, fmt.Errorf("xlsx: row %d after row %d", num, last)
		}
		last = num
		row := Row{Num: num}
		next := 0 // the column a cell without a reference occupies
		for _, xc := range xr.Cells {
			col := next
			if xc.R != "" {
				c, rn, err := parseRef(xc.R)
				if err != nil {
					return nil, err
				}
				if rn != num || c < next {
					return nil, fmt.Errorf("xlsx: cell %s is out of order in row %d", xc.R, num)
				}
				col = c
			}
			if col >= maxColumns {
				return nil, fmt.Errorf("xlsx: row %d has more than %d columns", num, maxColumns)
			}
			next = col + 1
			cell, err := value(xc.T, xc.V, xc.Is, shared)
			if err != nil {
				return nil, fmt.Errorf("xlsx: cell %s: %w", ref(col, num), err)
			}
			if cell.Kind != Empty {
				row.cols = append(row.cols, col)
				row.cells = append(row.cells, cell)
			}
		}
		if len(row.cols) > 0 {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

// rich is a string item: plain <t>, or rich-text runs <r><t>. Phonetic
// runs (<rPh>) are not part of the value and are not read.
type rich struct {
	T    string `xml:"t"`
	Runs []struct {
		T string `xml:"t"`
	} `xml:"r"`
}

func (s rich) text() string {
	var b strings.Builder
	b.WriteString(s.T)
	for _, r := range s.Runs {
		b.WriteString(r.T)
	}
	return b.String()
}

func value(t string, v *string, is *rich, shared []string) (Cell, error) {
	raw := ""
	if v != nil {
		raw = *v
	}
	switch t {
	case "inlineStr":
		if is == nil {
			return Cell{}, nil
		}
		return Cell{is.text(), Text}, nil
	case "s":
		i, err := strconv.Atoi(raw)
		if err != nil || i < 0 || i >= len(shared) {
			return Cell{}, fmt.Errorf("shared string %q does not exist", raw)
		}
		return Cell{shared[i], Text}, nil
	}
	if v == nil {
		return Cell{}, nil
	}
	switch t {
	case "", "n":
		return Cell{raw, Number}, nil
	case "str":
		return Cell{raw, Text}, nil
	case "b":
		return Cell{raw, Bool}, nil
	case "e":
		return Cell{raw, Error}, nil
	}
	return Cell{}, fmt.Errorf("unsupported cell type %q", t)
}

// parseRef splits a reference such as "AB12" into a 0-based column and a
// 1-based row.
func parseRef(s string) (col, row int, err error) {
	i := 0
	for i < len(s) && s[i] >= 'A' && s[i] <= 'Z' {
		col = col*26 + int(s[i]-'A'+1)
		if col > maxColumns {
			return 0, 0, fmt.Errorf("xlsx: cell %s is beyond column %d", s, maxColumns)
		}
		i++
	}
	row, err = strconv.Atoi(s[i:])
	if i == 0 || err != nil || row < 1 {
		return 0, 0, fmt.Errorf("xlsx: bad cell reference %q", s)
	}
	return col - 1, row, nil
}

func ref(col, row int) string {
	name := ""
	for c := col + 1; c > 0; c = (c - 1) / 26 {
		name = string(rune('A'+(c-1)%26)) + name
	}
	return name + strconv.Itoa(row)
}

type reader struct {
	files map[string]*zip.File
}

// read returns a part's bytes, refusing parts that inflate past maxEntry.
func (r reader) read(name string) ([]byte, error) {
	f := r.files[name]
	if f == nil {
		return nil, fmt.Errorf("xlsx: missing part %s", name)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("xlsx: %s: %w", name, err)
	}
	defer func() { _ = rc.Close() }() // a read-only part: read errors are reported by ReadAll
	b, err := io.ReadAll(io.LimitReader(rc, maxEntry+1))
	if err != nil {
		return nil, fmt.Errorf("xlsx: %s: %w", name, err)
	}
	if len(b) > maxEntry {
		return nil, fmt.Errorf("xlsx: %s is larger than %d bytes", name, maxEntry)
	}
	return b, nil
}

func (r reader) decode(name string, v any) error {
	b, err := r.read(name)
	if err != nil {
		return err
	}
	if err := xml.Unmarshal(b, v); err != nil {
		return fmt.Errorf("xlsx: %s: %w", name, err)
	}
	return nil
}

// firstSheet finds the part holding the workbook's first sheet, by its
// relationship id; part names are not guaranteed.
func (r reader) firstSheet() (string, error) {
	var wb struct {
		Sheets []struct {
			ID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := r.decode("xl/workbook.xml", &wb); err != nil {
		return "", err
	}
	if len(wb.Sheets) == 0 {
		return "", errors.New("xlsx: the workbook has no sheets")
	}
	var rels struct {
		Rels []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if err := r.decode("xl/_rels/workbook.xml.rels", &rels); err != nil {
		return "", err
	}
	for _, rel := range rels.Rels {
		if rel.ID == wb.Sheets[0].ID {
			if strings.HasPrefix(rel.Target, "/") {
				return strings.TrimPrefix(rel.Target, "/"), nil
			}
			return path.Join("xl", rel.Target), nil
		}
	}
	return "", fmt.Errorf("xlsx: no relationship for the first sheet (%q)", wb.Sheets[0].ID)
}

// sharedStrings returns the shared string table; a workbook may have none.
func (r reader) sharedStrings() ([]string, error) {
	if r.files["xl/sharedStrings.xml"] == nil {
		return nil, nil
	}
	var sst struct {
		Items []rich `xml:"si"`
	}
	if err := r.decode("xl/sharedStrings.xml", &sst); err != nil {
		return nil, err
	}
	out := make([]string, len(sst.Items))
	for i, s := range sst.Items {
		out[i] = s.text()
	}
	return out, nil
}
