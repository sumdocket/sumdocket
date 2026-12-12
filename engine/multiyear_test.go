package engine

import (
	"fmt"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/rulepack"
)

func TestEightYearReplay(t *testing.T) {
	in := defs + trade("buy", "2020-01-01", "80", "800")
	for y := 2020; y <= 2027; y++ {
		for _, suffix := range []string{"-01-01", "-12-31"} {
			day := dt(t, fmt.Sprint(y)+suffix)
			p, err := rulepack.Select(day)
			if err != nil || p.Key.TaxYear != y || p.Preview != (y == 2027) || (p.Schedule3 != nil) != (y == 2025) {
				t.Fatalf("pack for %s: %+v %v", day, p, err)
			}
		}
		in += trade("sell", fmt.Sprint(y)+"-12-31", "10", fmt.Sprint(120+2*(y-2020)))
	}
	entries := load(t, in)
	for y := 2020; y <= 2027; y++ {
		sum, err := Summarize(entries, dt(t, "2028-02-01"), nil, "T1", y)
		if err != nil {
			t.Fatal(err)
		}
		gain := 20 + 2*(y-2020)
		if len(sum.Dispositions) != 1 || sum.Dispositions[0].ACBAllocated.String() != "100" || sum.NetGainOrLoss.String() != fmt.Sprint(gain) || sum.TaxableCapitalGain.String() != fmt.Sprint(gain/2) || sum.Provisional != (y == 2027) || (len(sum.Schedule3) > 0) != (y == 2025) {
			t.Fatalf("%d: %+v", y, sum)
		}
		res, err := Compute(entries, dt(t, fmt.Sprint(y)+"-12-31"), nil)
		if err != nil || onlyPool(t, res).ACB.String() != fmt.Sprint(100*(2027-y)) {
			t.Fatalf("closing pool %d: %+v %v", y, res, err)
		}
	}
	// An unsupported future trade must not break an earlier as-of snapshot.
	entries = load(t, in+trade("buy", "2028-01-01", "1", "10"))
	if _, err := Compute(entries, dt(t, "2027-12-31"), nil); err != nil {
		t.Fatal(err)
	}
	if res, err := Compute(entries, dt(t, "2028-01-01"), nil); res != nil || !cite.IsCode(err, cite.ErrPackNotFound) {
		t.Fatalf("2028: %+v %v", res, err)
	}
}

func TestHistoricalCorporateActions(t *testing.T) {
	// 10.5 units cost 105, split to 21. Reinvest 5 for one unit, then return 22.
	in := defs + trade("buy", "2020-02-28", "10.5", "105") +
		`{"kind":"split","security":"S1","date":"2021-04-01","new":"2","old":"1"}` + "\n" +
		`{"kind":"reinvested_distribution","account":"A1","security":"S1","record_date":"2022-03-31","units":"1","amount":"5","currency":"CAD"}` + "\n" +
		`{"kind":"return_of_capital","security":"S1","record_date":"2023-03-31","per_unit":"1","currency":"CAD"}` + "\n" +
		trade("sell", "2024-02-29", "5.5", "40") + trade("sell", "2025-01-02", "16.5", "100")
	for year, gain := range map[int]string{2024: "18", 2025: "34"} {
		sum, err := Summarize(load(t, in), dt(t, "2027-01-01"), nil, "T1", year)
		if err != nil || sum.NetGainOrLoss.String() != gain {
			t.Fatalf("%d: %+v %v", year, sum, err)
		}
	}
}

func TestDecemberLossJanuaryRepurchase(t *testing.T) {
	for _, year := range []int{2024, 2026} {
		for _, tc := range []struct{ day, denied, acb, loss string }{{"30", "200", "550", "100"}, {"31", "0", "350", "200"}} {
			next := fmt.Sprint(year + 1)
			in := defs + trade("buy", "2020-05-01", "100", "1000") + trade("sell", fmt.Sprint(year)+"-12-31", "100", "600") +
				`{"kind":"registered_repurchase_declaration","sale":6,"quantity":"0"}` + "\n" + trade("buy", next+"-01-"+tc.day, "50", "350")
			entries := load(t, in)
			early, err := Summarize(entries, dt(t, next+"-01-15"), nil, "T1", year)
			if err != nil || !early.Provisional {
				t.Fatalf("open window: %+v %v", early, err)
			}
			asOf := dt(t, next+"-03-01")
			sum, err := Summarize(entries, asOf, nil, "T1", year)
			if err != nil || sum.Provisional || len(sum.Dispositions) != 1 || sum.Dispositions[0].Denied.String() != tc.denied || sum.NetCapitalLoss.String() != tc.loss {
				t.Fatalf("%d day %s: %+v %v", year, tc.day, sum, err)
			}
			res, err := Compute(entries, asOf, nil)
			if err != nil || onlyPool(t, res).ACB.String() != tc.acb {
				t.Fatalf("replacement: %+v %v", res, err)
			}
			later, err := Summarize(entries, asOf, nil, "T1", year+1)
			if err != nil || len(later.EarlierNetCapitalLosses) != 1 || later.EarlierNetCapitalLosses[0].NetCapitalLoss.String() != tc.loss || !later.NetGainOrLoss.IsZero() {
				t.Fatalf("carry: %+v %v", later, err)
			}
		}
	}
}

func TestForeignTradeAcrossRollover(t *testing.T) {
	in := usdJournal + usdTrade("buy", "2026-12-30", "100", "1000", "10") + usdTrade("sell", "2027-01-04", "100", "1200", "10")
	rates := usdRates(t, "2026-12-30=1.3000", "2027-01-04=1.4000")
	sum, err := Summarize(load(t, in), dt(t, "2027-02-28"), rates, "T1", 2027)
	if err != nil || sum.TotalProceeds.String() != "1680" || sum.NetGainOrLoss.String() != "353" || !sum.Provisional {
		t.Fatalf("FX: %+v %v", sum, err)
	}
}
