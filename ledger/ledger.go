// Package ledger defines the engine's output: per-pool running ACB with one
// row per event (decision 0001), every row carrying reason codes that
// resolve to citations.
//
// Values are exact. Rounding is a display concern of the CLI (decision
// 0015). WriteJSON gives a canonical, byte-stable serialization.
package ledger

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/money"
)

// Status says whether a row is final or still depends on an open
// superficial-loss window (decision 0004).
type Status string

// Row statuses.
const (
	Final       Status = "final"
	Provisional Status = "provisional"
)

// Disposition holds the figures of a sale row. GainLoss is before rule 4;
// Denied, PermanentlyDenied and Allowed are after it. A loss is negative.
type Disposition struct {
	Proceeds          money.Amount `json:"proceeds"`
	Outlays           money.Amount `json:"outlays"`
	ACBAllocated      money.Amount `json:"acb_allocated"`
	GainLoss          money.Amount `json:"gain_loss"`
	Denied            money.Amount `json:"denied"`
	PermanentlyDenied money.Amount `json:"permanently_denied"`
	Allowed           money.Amount `json:"allowed"`
}

// Row is one ledger row. Units and ACB "after" are the pool's running
// totals once the row applies.
type Row struct {
	Seq         event.Seq      `json:"seq"`
	Date        date.Date      `json:"date"`
	Event       string         `json:"event"`
	UnitsIn     money.Quantity `json:"units_in"`
	UnitsOut    money.Quantity `json:"units_out"`
	ACBDelta    money.Amount   `json:"acb_delta"`
	UnitsAfter  money.Quantity `json:"units_after"`
	ACBAfter    money.Amount   `json:"acb_after"`
	Disposition *Disposition   `json:"disposition,omitempty"`
	// FX is the exchange rate used for the row's foreign amounts and where it
	// came from (05 Part 7 D; decision 0024). Nil for a CAD row.
	FX      *fx.Translation `json:"fx,omitempty"`
	Status  Status          `json:"status"`
	Reasons []cite.Code     `json:"reasons"`
	Note    string          `json:"note,omitempty"` // e.g. an opening position's attestation
}

// Pool is one (taxpayer, security) identical-property pool (ITA 47(1)).
type Pool struct {
	Taxpayer event.TaxpayerID `json:"taxpayer"`
	Security event.SecurityID `json:"security"`
	Ticker   string           `json:"ticker,omitempty"`
	Units    money.Quantity   `json:"units"`
	ACB      money.Amount     `json:"acb"`
	Rows     []Row            `json:"rows"`
}

// CashPool is one taxpayer's holding of one foreign currency, which is
// property with its own ACB (05 rule 11), averaged across the taxpayer's
// accounts (decision 0034). Units are amounts of the currency.
type CashPool struct {
	Taxpayer event.TaxpayerID `json:"taxpayer"`
	Currency string           `json:"currency"`
	Units    money.Quantity   `json:"units"`
	ACB      money.Amount     `json:"acb"`
	Rows     []Row            `json:"rows"`
}

// Excluded is an event kept out of the capital ledger, with the reason.
type Excluded struct {
	Seq      event.Seq        `json:"seq"`
	Date     date.Date        `json:"date"`
	Event    string           `json:"event"`
	Taxpayer event.TaxpayerID `json:"taxpayer"`
	Security event.SecurityID `json:"security"`
	Reasons  []cite.Code      `json:"reasons"`
}

// Result is the full engine output for one as-of date.
type Result struct {
	AsOf        date.Date  `json:"as_of"`
	Provisional bool       `json:"provisional"`
	Pools       []Pool     `json:"pools"`
	Cash        []CashPool `json:"cash,omitempty"` // only when there is foreign cash
	Excluded    []Excluded `json:"excluded"`
}

// Validate checks the output invariants: every row and excluded event has at
// least one registered reason code, and Provisional matches the rows.
func (r *Result) Validate() error {
	anyProvisional := false
	for _, p := range r.Pools {
		for _, row := range p.Rows {
			if err := checkReasons(fmt.Sprintf("pool %s/%s seq %d", p.Taxpayer, p.Security, row.Seq), row.Reasons); err != nil {
				return err
			}
			switch row.Status {
			case Final:
			case Provisional:
				anyProvisional = true
			default:
				return fmt.Errorf("ledger: pool %s/%s seq %d has status %q", p.Taxpayer, p.Security, row.Seq, row.Status)
			}
		}
	}
	for _, c := range r.Cash {
		for _, row := range c.Rows {
			if err := checkReasons(fmt.Sprintf("cash %s/%s seq %d", c.Taxpayer, c.Currency, row.Seq), row.Reasons); err != nil {
				return err
			}
		}
	}
	for _, x := range r.Excluded {
		if err := checkReasons(fmt.Sprintf("excluded seq %d", x.Seq), x.Reasons); err != nil {
			return err
		}
	}
	if anyProvisional != r.Provisional {
		return fmt.Errorf("ledger: Provisional=%v but rows say %v", r.Provisional, anyProvisional)
	}
	return nil
}

func checkReasons(where string, codes []cite.Code) error {
	if len(codes) == 0 {
		return fmt.Errorf("ledger: %s has no reason code", where)
	}
	for _, c := range codes {
		if _, err := cite.Lookup(c); err != nil {
			return fmt.Errorf("ledger: %s: %w", where, err)
		}
	}
	return nil
}

// WriteJSON writes a Result or YearSummary as canonical, indented JSON with
// exact values.
func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
