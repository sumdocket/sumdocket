package engine

import (
	"github.com/sumdocket/sumdocket/cite"
	"strings"
	"testing"
)

func TestAnnualT1135RetainsEarlyDomesticUnknowns(t *testing.T) {
	for _, tc := range []struct {
		appearance string
		want       cite.ErrorCode
	}{
		{`,"specified_foreign_property":false`, cite.ErrLocationUndeclared},
		{"", cite.ErrSFPUndeclared},
	} {
		domestic := `{"kind":"define_account","id":"A3","taxpayer":"T1","type":"taxable"}` + "\n" +
			`{"kind":"define_security","id":"S2","issuer":"Y","class":"common","currency":"CAD"` + tc.appearance + `}` + "\n" +
			`{"kind":"classify","security":"S2","classification":"capital"}` + "\n"
		moves := strings.ReplaceAll(tradeIn("A3", "buy", "2025-01-06", "10", "20")+tradeIn("A3", "sell", "2025-02-07", "10", "30"), `"security":"S1"`, `"security":"S2"`)
		foreign := strings.Replace(openingShares("A1", "110000"), "2024-12-31", "2025-09-01", 1)
		sum, err := Summarize(load(t, t1135Journal("true", domestic, moves, foreign)), dt(t, "2025-12-31"), nil, "T1", 2025)
		if err != nil {
			t.Fatal(err)
		}
		if r := sum.T1135Refused; r == nil || r.Code != tc.want || sum.T1135 != nil {
			t.Fatalf("T1135 flag=%+v refusal=%+v want %v", sum.T1135, r, tc.want)
		}
	}
}

func TestAnnualT1135CarryInIsLastPositionNotPreviousPeak(t *testing.T) {
	opening := strings.Replace(openingShares("A1", "150000"), "2024-12-31", "2024-01-03", 1)
	in := t1135Journal("true", opening, trade("sell", "2024-06-03", "50", "90000"))
	sum, err := Summarize(load(t, in), dt(t, "2025-12-31"), nil, "T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	if f := sum.T1135; f == nil || f.MaxCostAmount.String() != "75000" || f.Required || f.FirstReached != dt(t, "2025-01-01") {
		t.Fatalf("T1135 %+v refusal %+v", f, sum.T1135Refused)
	}
}
