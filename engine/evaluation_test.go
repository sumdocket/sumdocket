package engine

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/ledger"
)

func TestEvaluationSummaries(t *testing.T) {
	for _, tc := range []struct {
		name, raw, asOf string
		tp              event.TaxpayerID
		years           []int
	}{
		{"superficial loss with spouse", couple + tradeIn("A1", "buy", "2025-01-06", "100", "1000") + tradeIn("A1", "sell", "2025-06-16", "100", "600") + `{"kind":"registered_repurchase_declaration","sale":8,"quantity":"0"}` + "\n" + tradeIn("A2", "buy", "2025-06-25", "150", "900"), "2025-12-31", "T1", []int{2025}},
		{"spouse with no sales", couple + tradeIn("A1", "buy", "2025-01-06", "100", "1000") + tradeIn("A1", "sell", "2025-06-16", "100", "2000"), "2025-12-31", "T2", nil},
		{"as of before sale", defs + trade("buy", "2025-01-06", "100", "1000") + trade("sell", "2025-06-16", "100", "2000"), "2025-03-01", "T1", nil},
		{"two years", defs + trade("buy", "2024-01-06", "100", "1000") + trade("sell", "2024-06-16", "1", "20") + trade("sell", "2025-06-16", "1", "20"), "2025-12-31", "T1", []int{2024, 2025}},
		{"foreign exact threshold", t1135Journal("true", openingShares("A1", "100000")), "2025-12-31", "T1", nil},
		{"foreign above threshold", t1135Journal("true", openingShares("A1", "100000.01")), "2025-12-31", "T1", nil},
		{"foreign missing attestation", t1135Journal("", openingShares("A1", "250000")), "2025-12-31", "T1", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entries := load(t, tc.raw)
			day := dt(t, tc.asOf)
			e, err := Evaluate(entries, day, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := e.DispositionYears(tc.tp); !reflect.DeepEqual(got, tc.years) {
				t.Fatalf("years %v; want %v", got, tc.years)
			}
			for _, y := range []int{2024, 2025, 2026, 2028} {
				t.Run(fmt.Sprint(y), func(t *testing.T) {
					t.Parallel()
					got, gerr := e.Summary(tc.tp, y)
					want, werr := Summarize(entries, day, nil, tc.tp, y)
					if fmt.Sprint(gerr) != fmt.Sprint(werr) {
						t.Fatalf("errors %v != %v", gerr, werr)
					}
					if gerr != nil {
						return
					}
					var g, w bytes.Buffer
					if err := ledger.WriteJSON(&g, got); err != nil {
						t.Fatal(err)
					}
					if err := ledger.WriteJSON(&w, want); err != nil {
						t.Fatal(err)
					}
					if g.String() != w.String() {
						t.Fatalf("prepared summary differs:\n%s\nwant:\n%s", g.String(), w.String())
					}
				})
			}
		})
	}
}

func TestEvaluationSummaryDoesNotExposeDividendReasons(t *testing.T) {
	entries := load(t, spinOff("USD", "8", "2", false))
	e, err := Evaluate(entries, dt(t, "2025-12-31"), usdRates(t, "2025-07-01=1.5"))
	if err != nil {
		t.Fatal(err)
	}
	one, err := e.Summary("T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	if len(one.DividendsInKind) != 1 || len(one.DividendsInKind[0].Reasons) == 0 {
		t.Fatalf("missing fixture dividend: %+v", one.DividendsInKind)
	}
	original := one.DividendsInKind[0].Reasons[0]
	one.DividendsInKind[0].Reasons[0] = cite.SpinOffElected
	two, err := e.Summary("T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	if got := two.DividendsInKind[0].Reasons[0]; got != original {
		t.Fatalf("caller mutation affected reusable evaluation: %s != %s", got, original)
	}
}

func BenchmarkSummaryPortfolios(b *testing.B) {
	for _, count := range []int{500, 2000} {
		var in strings.Builder
		in.WriteString(strings.Join(strings.Split(defs, "\n")[:2], "\n") + "\n")
		for i := range count {
			id := fmt.Sprintf("F%04d", i)
			fmt.Fprintf(&in, `{"kind":"define_security","id":"%s","issuer":"Fictional","class":"unit","ticker":"%s","currency":"CAD"}`+"\n", id, id)
			fmt.Fprintf(&in, `{"kind":"classify","security":"%s","classification":"capital"}`+"\n", id)
			in.WriteString(strings.ReplaceAll(trade("buy", "2025-02-03", "10", "100")+trade("sell", "2025-10-06", "4", "60"), `"security":"S1"`, `"security":"`+id+`"`))
		}
		entries := load(b, in.String())
		day := dt(b, "2025-12-31")
		b.Run(fmt.Sprintf("separate/%d", count), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Compute(entries, day, nil); err != nil {
					b.Fatal(err)
				}
				sum, err := Summarize(entries, day, nil, "T1", 2025)
				if err != nil || sum.NetGainOrLoss.Exact() != fmt.Sprint(count*20) {
					b.Fatalf("unexpected summary: %v %v", sum, err)
				}
			}
		})
		b.Run(fmt.Sprintf("prepared/%d", count), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				e, err := Evaluate(entries, day, nil)
				if err != nil {
					b.Fatal(err)
				}
				years := e.DispositionYears("T1")
				if len(years) != 1 || years[0] != 2025 {
					b.Fatalf("years %v", years)
				}
				sum, err := e.Summary("T1", 2025)
				if err != nil || sum.NetGainOrLoss.Exact() != fmt.Sprint(count*20) {
					b.Fatalf("unexpected summary: %v %v", sum, err)
				}
			}
		})
	}
}
