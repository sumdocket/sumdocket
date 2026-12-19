package engine

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
)

const sfpAttestation = "{\"kind\":\"attest_security_sfp\",\"security\":\"S1\",\"definition\":4,\"specified_foreign_property\":false,\"whole_history\":true}\n"
const locationAttestation = "{\"kind\":\"attest_account_location\",\"account\":\"A1\",\"definition\":2,\"location\":\"foreign\",\"whole_history\":true}\n"

func TestMissingT1135FactsRespectHistoricalReplayAndReversal(t *testing.T) {
	opening := openingShares("A1", "110000")
	sale := "{\"kind\":\"sell\",\"account\":\"A1\",\"security\":\"S1\",\"trade_date\":\"2025-06-02\",\"settlement_date\":\"2025-06-02\",\"quantity\":\"100\",\"proceeds\":\"120000\",\"commission\":\"0\",\"currency\":\"CAD\"}\n"
	missing := strings.Replace(t1135Journal("", opening, sale), `,"location":"canada"`, "", 1)
	asRequired := strings.Replace(t1135Journal("false", opening, sale), `"location":"canada"`, `"location":"foreign"`, 1)
	_, refusal := t1135Of(t, missing)
	if refusal == nil || refusal.Code != cite.ErrSFPUndeclared {
		t.Fatalf("wrong refusal: %+v", refusal)
	}
	_, refusal = t1135Of(t, missing+sfpAttestation)
	if refusal == nil || refusal.Code != cite.ErrLocationUndeclared {
		t.Fatalf("wrong refusal: %+v", refusal)
	}
	for _, dateYear := range []struct {
		date string
		year int
	}{{"2025-12-31", 2025}, {"2026-12-31", 2026}} {
		in := dt(t, dateYear.date)
		got, err := Summarize(load(t, missing+sfpAttestation+locationAttestation), in, nil, "T1", dateYear.year)
		if err != nil {
			t.Fatal(err)
		}
		want, err := Summarize(load(t, asRequired), in, nil, "T1", dateYear.year)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("summary differs from original complete definitions in %d: got %+v want %+v", dateYear.year, got, want)
		}
	}
	flag, refusal := t1135Of(t, missing+sfpAttestation+locationAttestation)
	if refusal != nil || flag == nil || !flag.Required || flag.MaxCostAmount.String() != "110000" || flag.FirstReached != dt(t, "2025-01-01") {
		t.Fatalf("invalid completed history %+v %+v", flag, refusal)
	}
	_, refusal = t1135Of(t, missing+sfpAttestation+locationAttestation+"{\"kind\":\"reversal\",\"target\":9}\n")
	if refusal == nil || refusal.Code != cite.ErrLocationUndeclared {
		t.Fatalf("reversal did not restore refusal %+v", refusal)
	}
	if flag, refusal = t1135Of(t, missing+sfpAttestation+locationAttestation+"{\"kind\":\"reversal\",\"target\":9}\n"+locationAttestation); flag == nil || refusal != nil {
		t.Fatalf("reattestation failed %+v %+v", flag, refusal)
	}
}

func TestMissingT1135RefusalHasTypedTargets(t *testing.T) {
	_, r := t1135Of(t, t1135Journal("", openingShares("A1", "1000")))
	if r == nil || r.MissingT1135 == nil || len(r.MissingT1135.Securities) != 1 || r.MissingT1135.Securities[0] != "S1" {
		t.Fatalf("missing security targets: %+v", r)
	}
	_, r = t1135Of(t, t1135Journal("false", openingShares("", "1000")))
	if r == nil || r.MissingT1135 == nil || !r.MissingT1135.UnattributedOpening || len(r.MissingT1135.Accounts) != 0 {
		t.Fatalf("unattributed opening presented as account: %+v", r)
	}
	_, r = t1135Of(t, strings.Replace(t1135Journal("false", openingShares("A1", "1000")), `,"location":"canada"`, "", 1))
	if r == nil || r.MissingT1135 == nil || r.MissingT1135.UnattributedOpening || len(r.MissingT1135.Accounts) != 1 || r.MissingT1135.Accounts[0] != "A1" {
		t.Fatalf("missing location targets: %+v", r)
	}
}
