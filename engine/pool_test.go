package engine

import (
	"testing"

	"github.com/sumdocket/sumdocket/cite"
)

// Decision 0010: selling more units than the pool holds is an error.
func TestOversellIsAnError(t *testing.T) {
	in := defs + trade("buy", "2025-02-03", "100", "1000") + trade("sell", "2025-04-07", "150", "1800")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"))
	if res != nil || !cite.IsCode(err, cite.ErrInsufficientUnits) {
		t.Errorf("res = %v, err = %v; want nil, %s", res, err, cite.ErrInsufficientUnits)
	}
}

// Allocation stays exact when the average cost does not terminate.
func TestPartialAllocationIsExact(t *testing.T) {
	in := defs + trade("buy", "2025-02-03", "3", "100") + trade("sell", "2025-04-07", "1", "50")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"))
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
