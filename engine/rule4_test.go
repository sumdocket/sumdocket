package engine

import (
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/ledger"
)

const couple = `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_taxpayer","id":"T2","spouse_of":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_account","id":"A2","taxpayer":"T2","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
`

// tradeIn is trade in the given account instead of A1.
func tradeIn(account, kind, tradeDate, qty, amount string) string {
	return strings.Replace(trade(kind, tradeDate, qty, amount), `"account":"A1"`, `"account":"`+account+`"`, 1)
}

// Decision 0003: when the seller and the spouse both hold substituted
// property at the window's end, the denial is split by units held.
func TestDenialSplitBetweenSellerAndSpouse(t *testing.T) {
	in := couple +
		tradeIn("A1", "buy", "2025-01-06", "100", "1000") + // seq 7
		tradeIn("A1", "sell", "2025-06-16", "100", "600") + // seq 8: $400 loss
		`{"kind":"registered_repurchase_declaration","sale":8,"quantity":"0"}` + "\n" +
		tradeIn("A1", "buy", "2025-06-20", "50", "300") + // seq 10
		tradeIn("A2", "buy", "2025-06-25", "150", "900") // seq 11
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	// min(sold 100, acquired 200, held 200) = 100: all $400 denied, split
	// 50:150 by units held at the window's end.
	t1, t2 := res.Pools[0], res.Pools[1]
	if got := t1.Rows[1].Disposition.Denied.String(); got != "400" {
		t.Errorf("denied = %s, want 400", got)
	}
	if t1.ACB.String() != "400" || t2.ACB.String() != "1200" {
		t.Errorf("ACB T1 = %s (want 300+100), T2 = %s (want 900+300)", t1.ACB, t2.ACB)
	}
	// Both additions are dated on the last qualifying acquisition (decision 0008).
	for _, p := range []ledger.Pool{t1, t2} {
		add := p.Rows[len(p.Rows)-1]
		if add.Event != "superficial_loss_acb_add" || add.Date.String() != "2025-06-25" || add.Seq != 8 {
			t.Errorf("%s addition row = %+v", p.Taxpayer, add)
		}
	}
}

// Decision 0004: rows after a provisional ACB addition depend on it.
func TestRowsAfterProvisionalAdditionAreProvisional(t *testing.T) {
	in := defs +
		trade("buy", "2025-01-06", "100", "1000") + // seq 5
		trade("sell", "2025-06-16", "100", "600") + // seq 6
		`{"kind":"registered_repurchase_declaration","sale":6,"quantity":"0"}` + "\n" +
		trade("buy", "2025-06-25", "100", "700") + // seq 8
		`{"kind":"ticker_change","security":"S1","date":"2025-06-30","new_ticker":"NEW"}` + "\n" // seq 9
	res, err := Compute(load(t, in), dt(t, "2025-07-01"), nil)
	if err != nil {
		t.Fatal(err)
	}
	rows := res.Pools[0].Rows
	want := []ledger.Status{ledger.Final, ledger.Provisional, ledger.Final, ledger.Provisional, ledger.Provisional}
	if len(rows) != len(want) {
		t.Fatalf("%d rows, want %d", len(rows), len(want))
	}
	for i, r := range rows {
		if r.Status != want[i] {
			t.Errorf("row %d (%s seq %d) status %s, want %s", i, r.Event, r.Seq, r.Status, want[i])
		}
	}
}
