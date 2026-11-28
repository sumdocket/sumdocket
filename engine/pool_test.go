package engine

import (
	"testing"

	"github.com/sumdocket/sumdocket/cite"
)

// Decision 0010: selling more units than the pool holds is an error.
func TestOversellIsAnError(t *testing.T) {
	in := defs + trade("buy", "2025-02-03", "100", "1000") + trade("sell", "2025-04-07", "150", "1800")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if res != nil || !cite.IsCode(err, cite.ErrInsufficientUnits) {
		t.Errorf("res = %v, err = %v; want nil, %s", res, err, cite.ErrInsufficientUnits)
	}
}

// Allocation stays exact when the average cost does not terminate.
func TestPartialAllocationIsExact(t *testing.T) {
	in := defs + trade("buy", "2025-02-03", "3", "100") + trade("sell", "2025-04-07", "1", "50")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	sale := res.Pools[0].Rows[1]
	if got := sale.Disposition.ACBAllocated.String(); got != "100/3" {
		t.Errorf("allocated = %s, want 100/3", got)
	}
	if got := sale.Disposition.GainLoss.String(); got != "50/3" {
		t.Errorf("gain = %s, want 50/3", got)
	}
	if got := res.Pools[0].ACB.String(); got != "200/3" {
		t.Errorf("remaining ACB = %s, want 200/3", got)
	}
}

// A pool opened after a ticker change starts with the new ticker, and a
// change only adds rows to pools that already exist (decision 0006).
func TestTickerChangeBeforeFirstBuy(t *testing.T) {
	in := `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","ticker":"OLD","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
{"kind":"ticker_change","security":"S1","date":"2025-01-02","new_ticker":"NEW"}
` + trade("buy", "2025-02-03", "10", "100")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	p := res.Pools[0]
	if p.Ticker != "NEW" || len(p.Rows) != 1 {
		t.Errorf("ticker %s, %d rows; want NEW, 1 row", p.Ticker, len(p.Rows))
	}
}
