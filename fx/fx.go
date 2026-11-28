// Package fx reads Bank of Canada exchange rates and answers which rate
// applies to a date (05 rule 11; decisions 0024, 0031, 0032).
//
// Rates come only from Valet observations files the user downloads. This
// package never uses the network. A rate is 1 unit of foreign currency in
// Canadian dollars, used exactly as published.
package fx

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/money"
)

// maxGapDays is the longest run of calendar days between two observations
// of a series over which the closest preceding day may still be used. The
// longest ordinary gap in ten years of Bank data is 5 days (decision 0032).
const maxGapDays = 10

// seriesName matches the Valet series that are exchange rates into CAD.
// The direction is fixed by the name: 1 CCC = v CAD.
var seriesName = regexp.MustCompile(`^FX([A-Z]{3})CAD$`)

// File is one parsed rates file.
type File struct {
	Name   string                   // as given on the command line
	SHA256 string                   // hex SHA-256 of the file's exact bytes: its identity
	series map[string][]observation // by currency code
}

type observation struct {
	date date.Date
	rate money.Quantity
	file *File
}

// Read parses a Valet observations JSON document, single-series or group
// (slice D plan §1.2). Any departure from that format refuses the whole
// file with E.R11.RATES_FILE_INVALID.
func Read(name string, r io.Reader) (*File, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, cite.ErrRatesFileInvalid.Newf("%s: %v", name, err)
	}
	var doc struct {
		SeriesDetail map[string]json.RawMessage   `json:"seriesDetail"`
		Observations []map[string]json.RawMessage `json:"observations"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, cite.ErrRatesFileInvalid.Newf("%s: not a Valet JSON document: %v", name, err)
	}
	if doc.SeriesDetail == nil || doc.Observations == nil {
		return nil, cite.ErrRatesFileInvalid.Newf("%s: missing seriesDetail or observations; download a Valet observations file", name)
	}
	sum := sha256.Sum256(raw)
	f := &File{Name: name, SHA256: hex.EncodeToString(sum[:]), series: map[string][]observation{}}

	currency := map[string]string{} // Valet series key -> currency
	for key := range doc.SeriesDetail {
		if m := seriesName.FindStringSubmatch(key); m != nil {
			currency[key] = m[1]
		}
	}
	keys := slices.Sorted(maps.Keys(currency))
	if len(keys) == 0 {
		return nil, cite.ErrRatesFileInvalid.Newf("%s: no FX<CCC>CAD exchange-rate series", name)
	}

	var previous date.Date
	for i, row := range doc.Observations {
		d, err := rowDate(row)
		if err != nil {
			return nil, cite.ErrRatesFileInvalid.Newf("%s: observation %d: %v", name, i+1, err)
		}
		if i > 0 && !d.After(previous) {
			return nil, cite.ErrRatesFileInvalid.Newf("%s: observation %d: date %s does not follow %s; dates must be strictly increasing (download with order_dir=asc, or without order_dir)",
				name, i+1, d, previous)
		}
		previous = d
		for _, key := range keys {
			cell, ok := row[key]
			if !ok {
				continue // not published that day (plan §1.2 rule 4)
			}
			rate, err := cellRate(cell)
			if err != nil {
				return nil, cite.ErrRatesFileInvalid.Newf("%s: %s on %s: %v", name, key, d, err)
			}
			cur := currency[key]
			f.series[cur] = append(f.series[cur], observation{date: d, rate: rate, file: f})
		}
	}
	return f, nil
}

func rowDate(row map[string]json.RawMessage) (date.Date, error) {
	var s string
	if err := json.Unmarshal(row["d"], &s); err != nil {
		return date.Date{}, fmt.Errorf(`missing or non-string "d"`)
	}
	return date.Parse(s)
}

// cellRate parses {"v": "1.4348"}: a positive decimal string with at most
// money.MaxInputDecimals places, kept exactly (decision 0031).
func cellRate(cell json.RawMessage) (money.Quantity, error) {
	var v struct {
		V *string `json:"v"`
	}
	if err := json.Unmarshal(cell, &v); err != nil || v.V == nil {
		return money.Quantity{}, fmt.Errorf(`missing or non-string "v"`)
	}
	q, err := money.ParseQuantity(*v.V)
	if err != nil {
		return money.Quantity{}, fmt.Errorf("value %q: %v", *v.V, err)
	}
	if q.IsZero() {
		return money.Quantity{}, fmt.Errorf("value %q is zero", *v.V)
	}
	return q, nil
}

// Table holds the observations of one or more rates files, merged per
// currency. A nil *Table has no series.
type Table struct {
	series map[string][]observation
}

// Merge combines rates files. Two files that give different rates for the
// same currency and date are refused with E.R11.RATE_CONFLICT; an identical
// overlap keeps the first file's observation.
func Merge(files ...*File) (*Table, error) {
	byDate := map[string]map[date.Date]observation{}
	for _, f := range files {
		for _, cur := range slices.Sorted(maps.Keys(f.series)) { // deterministic first conflict
			obs := f.series[cur]
			if byDate[cur] == nil {
				byDate[cur] = map[date.Date]observation{}
			}
			for _, o := range obs {
				prior, seen := byDate[cur][o.date]
				switch {
				case !seen:
					byDate[cur][o.date] = o
				case prior.rate.Cmp(o.rate) != 0:
					return nil, cite.ErrRateConflict.Newf("FX%sCAD on %s: %s gives %s but %s gives %s",
						cur, o.date, prior.file.Name, prior.rate, f.Name, o.rate)
				}
			}
		}
	}
	t := &Table{series: map[string][]observation{}}
	for cur, m := range byDate {
		t.series[cur] = slices.SortedFunc(maps.Values(m), func(a, b observation) int { return a.date.Compare(b.date) })
	}
	return t, nil
}

// Translation is the rate used for one foreign amount, with where it came
// from (05 Part 7 D; decision 0024 point 3).
type Translation struct {
	Currency     string         `json:"currency"`      // CCC: 1 CCC = Rate CAD
	Series       string         `json:"series"`        // FXCCCCAD
	LegDate      date.Date      `json:"leg_date"`      // the date of the amount being translated
	ObservedDate date.Date      `json:"observed_date"` // the date of the rate used
	Rate         money.Quantity `json:"rate"`          // exactly as published
	Preceding    bool           `json:"preceding"`     // ObservedDate is the closest preceding quoted day
	File         string         `json:"file"`          // the rates file's name
	SHA256       string         `json:"sha256"`        // the rates file's identity
}

// Rate returns the rate for currency on d (slice D plan §1.4): the day's
// observation, or the closest preceding one when a later observation proves
// the gap is closed and the gap is at most maxGapDays.
func (t *Table) Rate(currency string, d date.Date) (Translation, error) {
	var obs []observation
	if t != nil {
		obs = t.series[currency]
	}
	if len(obs) == 0 {
		return Translation{}, cite.ErrSeriesMissing.Newf("no FX%sCAD rates: pass a Bank of Canada rates file for %s with -rates", currency, currency)
	}
	first, last := obs[0].date, obs[len(obs)-1].date
	if d.Before(first) || d.After(last) {
		return Translation{}, cite.ErrRateNotCovered.Newf("%s on %s: the rates files cover FX%sCAD from %s to %s; download a file that covers this date",
			currency, d, currency, first, last)
	}
	i, exact := slices.BinarySearchFunc(obs, d, func(o observation, d date.Date) int { return o.date.Compare(d) })
	if exact {
		return translation(currency, d, obs[i], false), nil
	}
	before, after := obs[i-1], obs[i] // first <= d <= last, so both exist
	if after.date.Compare(before.date.AddDays(maxGapDays)) > 0 {
		return Translation{}, cite.ErrRateGap.Newf("%s on %s: the Bank of Canada published no FX%sCAD rate between %s and %s, so %s was not being quoted for that period and the closest preceding rate does not apply across a gap longer than %d days (decision 0032). If you expected rates in that period, download the file again",
			currency, d, currency, before.date, after.date, currency, maxGapDays)
	}
	return translation(currency, d, before, true), nil
}

func translation(currency string, leg date.Date, o observation, preceding bool) Translation {
	return Translation{
		Currency: currency, Series: "FX" + currency + "CAD",
		LegDate: leg, ObservedDate: o.date, Rate: o.rate, Preceding: preceding,
		File: o.file.Name, SHA256: o.file.SHA256,
	}
}

// Currencies returns the currencies the file has rates for, sorted.
func (f *File) Currencies() []string {
	return slices.Sorted(maps.Keys(f.series))
}

// Coverage returns the first and last observation dates for currency, or
// ok false when the file has none.
func (f *File) Coverage(currency string) (first, last date.Date, ok bool) {
	obs := f.series[currency]
	if len(obs) == 0 {
		return date.Date{}, date.Date{}, false
	}
	return obs[0].date, obs[len(obs)-1].date, true
}
