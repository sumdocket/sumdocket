// Package date provides a calendar date with no time of day and no time
// zone. Tax events are recognised on calendar dates (decision 0007), so the
// engine never handles timestamps.
package date

import (
	"errors"
	"fmt"
	"regexp"
	"time"
)

// ErrInvalidDate reports malformed or impossible date input.
var ErrInvalidDate = errors.New("date: invalid date")

// Date is a calendar date. The zero value is not a valid date; IsZero
// reports it.
type Date struct {
	t time.Time // always midnight UTC
}

var isoDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Parse parses a strict ISO 8601 calendar date, YYYY-MM-DD.
func Parse(s string) (Date, error) {
	if !isoDate.MatchString(s) {
		return Date{}, fmt.Errorf("%w: %q (want YYYY-MM-DD)", ErrInvalidDate, s)
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return Date{}, fmt.Errorf("%w: %q", ErrInvalidDate, s)
	}
	return Date{t}, nil
}

// String returns the date as YYYY-MM-DD.
func (d Date) String() string {
	if d.IsZero() {
		return "0000-00-00"
	}
	return d.t.Format(time.DateOnly)
}

// IsZero reports whether d is the zero value.
func (d Date) IsZero() bool { return d.t.IsZero() }

// Year returns the calendar year.
func (d Date) Year() int { return d.t.Year() }

// AddDays returns d plus n calendar days (n may be negative).
func (d Date) AddDays(n int) Date { return Date{d.t.AddDate(0, 0, n)} }

// DaysSince returns the number of calendar days from o to d; negative when
// d is before o.
func (d Date) DaysSince(o Date) int { return int(d.t.Sub(o.t).Hours()) / 24 }

// Compare returns -1, 0 or +1.
func (d Date) Compare(o Date) int { return d.t.Compare(o.t) }

// Before reports whether d is strictly before o.
func (d Date) Before(o Date) bool { return d.Compare(o) < 0 }

// After reports whether d is strictly after o.
func (d Date) After(o Date) bool { return d.Compare(o) > 0 }

// MarshalText encodes the date as YYYY-MM-DD.
func (d Date) MarshalText() ([]byte, error) { return []byte(d.String()), nil }
