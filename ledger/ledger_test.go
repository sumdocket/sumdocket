package ledger

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/money"
)

func dt(s string) date.Date {
	d, err := date.Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

func amt(s string) money.Amount {
	a, err := money.ParseAmount(s)
	if err != nil {
		panic(err)
	}
	return a
}

func qty(s string) money.Quantity {
	q, err := money.ParseQuantity(s)
	if err != nil {
		panic(err)
	}
	return q
}

func sample() *Result {
	return &Result{
		AsOf: dt("2025-12-31"),
		Pools: []Pool{
			{Taxpayer: "T2", Security: "S1", Units: qty("0"), ACB: amt("0"), Rows: []Row{}},
			{Taxpayer: "T1", Security: "S1", Units: qty("100"), ACB: amt("1010"), Rows: []Row{{
				Seq: 4, Date: dt("2025-02-03"), Event: "buy",
				UnitsIn: qty("100"), ACBDelta: amt("1010"), UnitsAfter: qty("100"), ACBAfter: amt("1010"),
				Status: Final, Reasons: []cite.Code{cite.ACBAcquisitionCost, cite.PoolAdd},
			}}},
		},
		Excluded: []Excluded{},
	}
}

func TestValidate(t *testing.T) {
	r := sample()
	if err := r.Validate(); err != nil {
		t.Fatalf("Validate(sample): %v", err)
	}
	r.Pools[1].Rows[0].Reasons = nil
	if err := r.Validate(); err == nil {
		t.Error("row without reasons must fail validation")
	}
	r = sample()
	r.Pools[1].Rows[0].Reasons = []cite.Code{"R99.X.Y"}
	if err := r.Validate(); err == nil {
		t.Error("unregistered reason must fail validation")
	}
	r = sample()
	r.Pools[1].Rows[0].Status = Provisional
	if err := r.Validate(); err == nil {
		t.Error("provisional row with Result.Provisional=false must fail")
	}
	r.Provisional = true
	if err := r.Validate(); err != nil {
		t.Errorf("consistent provisional result: %v", err)
	}
	r.Pools[1].Rows[0].Status = "maybe"
	if err := r.Validate(); err == nil {
		t.Error("unknown status must fail")
	}
}

func TestSort(t *testing.T) {
	r := sample()
	r.Excluded = []Excluded{{Seq: 9, Reasons: []cite.Code{cite.ClassBusinessExcluded}}, {Seq: 5, Reasons: []cite.Code{cite.ClassBusinessExcluded}}}
	r.Sort()
	if r.Pools[0].Taxpayer != "T1" || r.Excluded[0].Seq != 5 {
		t.Errorf("Sort: pools %s..., excluded %d...", r.Pools[0].Taxpayer, r.Excluded[0].Seq)
	}
}

func TestWriteJSONIsExactAndStable(t *testing.T) {
	r := sample()
	third, _ := amt("1").DivQuantity(qty("3"))
	r.Pools[1].Rows[0].ACBDelta = third
	var a, b bytes.Buffer
	if err := WriteJSON(&a, r); err != nil {
		t.Fatal(err)
	}
	if err := WriteJSON(&b, r); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Error("WriteJSON not stable")
	}
	s := a.String()
	for _, want := range []string{`"acb_delta": "1/3"`, `"as_of": "2025-12-31"`, `"R02.ACB.ACQUISITION_COST"`} {
		if !strings.Contains(s, want) {
			t.Errorf("JSON lacks %s:\n%s", want, s)
		}
	}
	if strings.Contains(s, `"disposition"`) {
		t.Error("nil disposition should be omitted")
	}
}

func TestCitations(t *testing.T) {
	cs := Citations([]cite.Code{cite.SLDenied, cite.SLRegisteredPermanent})
	// Both codes cite ITA 54 and 40(2)(g)(i); duplicates collapse.
	if len(cs) != 2 {
		t.Errorf("Citations = %v, want 2 unique", cs)
	}
}
