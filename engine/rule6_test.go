package engine

import (
	"strings"
	"testing"
)

const roc = `{"kind":"return_of_capital","security":"S1","record_date":"2025-03-31","per_unit":"0.5","currency":"CAD"}` + "\n"

// Every holder's pool is reduced by the per-unit amount times its own units
// (decision 0020).
func TestReturnOfCapitalAppliesToEachHolder(t *testing.T) {
	in := couple +
		tradeIn("A1", "buy", "2025-01-06", "100", "1000") +
		tradeIn("A2", "buy", "2025-01-07", "40", "400") +
		roc
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Pools[0].ACB.String(); got != "950" {
		t.Errorf("T1 ACB = %s, want 1000 - 100 x 0.5 = 950", got)
	}
	if got := res.Pools[1].ACB.String(); got != "380" {
		t.Errorf("T2 ACB = %s, want 400 - 40 x 0.5 = 380", got)
	}
}

// A business-classified security has no capital pool to reduce.
func TestReturnOfCapitalOnBusinessSecurityIsExcluded(t *testing.T) {
	business := strings.Replace(defs, `"classification":"capital"`, `"classification":"business"`, 1)
	res, err := Compute(load(t, business+trade("buy", "2025-01-06", "100", "1000")+roc), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Pools) != 0 || len(res.Excluded) != 2 || res.Excluded[1].Event != "return_of_capital" {
		t.Errorf("pools %d, excluded %+v", len(res.Pools), res.Excluded)
	}
}
