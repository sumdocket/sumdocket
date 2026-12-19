package engine

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
)

// scanEvaluation independently exercises the general position scanner at every
// event, including for fixtures the guarded fast path can handle.
func scanEvaluation(t *testing.T, entries []journal.Entry, day date.Date, rates *fx.Table) *Evaluation {
	t.Helper()
	s, err := newState(entries, day)
	if err != nil {
		t.Fatal(err)
	}
	s.rates = rates
	if err := s.classifyAll(); err != nil {
		t.Fatal(err)
	}
	if err := s.recordMoves(); err != nil {
		t.Fatal(err)
	}
	for _, it := range s.items {
		if err := s.apply(it); err != nil {
			t.Fatal(err)
		}
		for _, a := range s.pending[it.entry.Seq] {
			s.addACB(it, a)
		}
		if err := s.trackHoldings(it); err != nil {
			t.Fatal(err)
		}
		if err := s.snapshotT1135(it); err != nil {
			t.Fatal(err)
		}
	}
	return &Evaluation{state: s, result: s.result(), asOf: day}
}

func TestTradePositionMatchesScanner(t *testing.T) {
	const accounts = `{"kind":"define_taxpayer","id":"T2"}
{"kind":"define_account","id":"A3","taxpayer":"T1","type":"taxable"}
{"kind":"define_account","id":"A4","taxpayer":"T2","type":"taxable","location":"canada"}
`
	sec := func(code, curr, attest, class string) string {
		if attest != "" {
			attest = `,"specified_foreign_property":` + attest
		}
		return fmt.Sprintf(`{"kind":"define_security","id":"%s","issuer":"Fictional","class":"common","currency":"%s"%s}
{"kind":"classify","security":"%s","classification":"%s"}
`, code, curr, attest, code, class)
	}
	move := func(account, id, kind, day, units, amount string) string {
		return strings.ReplaceAll(tradeIn(account, kind, day, units, amount), `"security":"S1"`, `"security":"`+id+`"`)
	}
	plain := t1135Journal("true", accounts, sec("C1", "CAD", "true", "capital"),
		move("A1", "C1", "buy", "2024-06-03", "100", "250000"),
		move("A4", "C1", "buy", "2024-06-03", "100", "100000"),
		move("A2", "C1", "buy", "2024-06-04", "5", "15000"),
		move("A1", "C1", "sell", "2025-01-02", "15", "30000"),
		move("A1", "C1", "buy", "2025-01-06", "15", "35000"),
		move("A4", "C1", "sell", "2025-07-02", "100", "120000"),
		move("A1", "C1", "sell", "2026-02-05", "100", "410000"),
		`{"kind":"registered_repurchase_declaration","sale":14,"quantity":"0"}`+"\n",
	)
	// Multiple accounts can contribute one missing attestation. Keep it
	// while either holds it, but do not carry it forever after both sell.
	unknowns := t1135Journal("true", sec("U1", "CAD", "", "capital"), sec("U2", "CAD", "false", "capital"), accounts,
		move("A1", "U1", "buy", "2024-06-03", "10", "100"),
		move("A3", "U1", "buy", "2024-06-04", "10", "100"),
		move("A3", "U2", "buy", "2024-06-04", "10", "100"),
		move("A1", "S1", "buy", "2024-06-04", "10", "110000"),
		move("A1", "U1", "sell", "2024-07-04", "10", "110"),
		move("A3", "U1", "sell", "2025-02-04", "10", "130"),
		move("A3", "U2", "sell", "2026-02-05", "10", "130"),
	)
	var large strings.Builder
	large.WriteString(t1135Journal("true", accounts))
	for i := range 2000 {
		id := fmt.Sprintf("F%04d", i)
		large.WriteString(sec(id, "CAD", []string{"true", "false", ""}[i%3], "capital"))
		account := []string{"A1", "A3", "A4"}[i%3]
		large.WriteString(move(account, id, "buy", "2024-06-03", "10", "100"))
		large.WriteString(move(account, id, "sell", "2025-06-03", "4", "60"))
		large.WriteString(move(account, id, "sell", "2026-06-03", "6", "90"))
	}
	for _, tc := range []struct {
		name, in string
		fast     bool
		rates    *fx.Table
	}{
		{"cad foreign property and superficial loss", plain, true, nil},
		{"refusal and year carry", unknowns, true, nil},
		{"2000 holdings", large.String(), true, nil},
		{"proportional location", t1135Journal("false", move("A2", "S1", "buy", "2025-02-03", "10", "100")), false, nil},
		{"foreign FX and split", t1135Journal("true", openingCash("A1", "2000", "2600"), usdTrade("buy", "2025-02-03", "10", "100", "0"),
			`{"kind":"split","security":"S1","date":"2025-04-02","old":"1","new":"2"}`+"\n"), false, usdRates(t, "2025-02-03=1.30")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entries := load(t, tc.in)
			day := dt(t, "2026-12-31")
			s, err := newState(entries, day)
			if err != nil {
				t.Fatal(err)
			}
			if actual := s.newTradePositions() != nil; actual != tc.fast {
				t.Fatalf("fast path=%v, want %v", actual, tc.fast)
			}
			got, err := Evaluate(entries, day, tc.rates)
			if err != nil {
				t.Fatal(err)
			}
			want := scanEvaluation(t, entries, day, tc.rates)
			compare := func(label string, a, b any) {
				t.Helper()
				var x, y bytes.Buffer
				if err := ledger.WriteJSON(&x, a); err != nil {
					t.Fatal(err)
				}
				if err := ledger.WriteJSON(&y, b); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(x.Bytes(), y.Bytes()) {
					t.Fatalf("%s differs: got %.600s, want %.600s", label, x.Bytes(), y.Bytes())
				}
			}
			compare("whole ledger", got.result, want.result)
			for _, tp := range []event.TaxpayerID{"T1", "T2"} {
				if !s.ctx.taxpayers[tp] {
					continue
				}
				for year := 2024; year <= 2026; year++ {
					a, err := got.Summary(tp, year)
					if err != nil {
						t.Fatal(err)
					}
					b, err := want.Summary(tp, year)
					if err != nil {
						t.Fatal(err)
					}
					compare(fmt.Sprintf("%s %d", tp, year), a, b)
				}
			}
		})
	}
}
