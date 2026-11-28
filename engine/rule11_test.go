package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/ledger"
)

// usdJournal defines T1, A1 and a capital S1 (seq 1-4), and US$10,000 of
// opening cash at a CAD cost of $13,000 (seq 5) for USD trades to spend.
const usdJournal = defs + `{"kind":"opening_foreign_cash","account":"A1","date":"2024-12-31","currency":"USD","amount":"10000","acb":"13000","attestation":"test"}` + "\n"

// usdRates returns a table of FXUSDCAD observations, each "date=rate".
func usdRates(t *testing.T, obs ...string) *fx.Table {
	t.Helper()
	var rows []string
	for _, o := range obs {
		d, v, _ := strings.Cut(o, "=")
		rows = append(rows, `{"d":"`+d+`","FXUSDCAD":{"v":"`+v+`"}}`)
	}
	doc := `{"seriesDetail":{"FXUSDCAD":{}},"observations":[` + strings.Join(rows, ",") + `]}`
	f, err := fx.Read("usd.json", strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	tb, err := fx.Merge(f)
	if err != nil {
		t.Fatal(err)
	}
	return tb
}

func usdTrade(kind, tradeDate, qty, amount, commission string) string {
	line := strings.Replace(trade(kind, tradeDate, qty, amount), `"currency":"CAD"`, `"currency":"USD"`, 1)
	return strings.Replace(line, `"commission":"0"`, `"commission":"`+commission+`"`, 1)
}

func onlyPool(t *testing.T, res *ledger.Result) ledger.Pool {
	t.Helper()
	if len(res.Pools) != 1 {
		t.Fatalf("pools = %+v, want one", res.Pools)
	}
	return res.Pools[0]
}

// 05 rule 11's example: each leg at its own date's rate. Buy US$1,000 +
// US$10 at 1.30 gives ACB $1,313; sell US$1,200 less US$10 at 1.40 gives
// proceeds $1,680, expense $14 and gain $353.
func TestForeignTradeTranslatedAtEachLegsDate(t *testing.T) {
	in := usdJournal + usdTrade("buy", "2025-02-03", "100", "1000", "10") + usdTrade("sell", "2025-08-05", "100", "1200", "10")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-02-03=1.3000", "2025-08-05=1.4000"))
	if err != nil {
		t.Fatal(err)
	}
	rows := onlyPool(t, res).Rows
	buy, sell := rows[0], rows[1]
	if buy.ACBDelta.String() != "1313" || buy.FX == nil || buy.FX.Rate.String() != "1.3" || !slices.Contains(buy.Reasons, cite.FXTranslated) {
		t.Errorf("buy: %+v, fx %+v; want ACB 1313 at 1.3", buy, buy.FX)
	}
	d := sell.Disposition
	if d.Proceeds.String() != "1680" || d.Outlays.String() != "14" || d.ACBAllocated.String() != "1313" || d.GainLoss.String() != "353" {
		t.Errorf("sell: %+v; want proceeds 1680, outlays 14, ACB 1313, gain 353", d)
	}
	if sell.FX == nil || sell.FX.LegDate != dt(t, "2025-08-05") || sell.FX.SHA256 == "" {
		t.Errorf("sell fx: %+v; want the 2025-08-05 rate with its file hash", sell.FX)
	}
}

// A trade on a day with no rate, between two that have one, uses the
// closest preceding rate and says so.
func TestForeignTradeOnUnquotedDay(t *testing.T) {
	in := usdJournal + usdTrade("buy", "2025-02-08", "10", "100", "0") // a Saturday
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-02-07=1.4300", "2025-02-10=1.4400"))
	if err != nil {
		t.Fatal(err)
	}
	buy := onlyPool(t, res).Rows[0]
	if buy.ACBDelta.String() != "143" || !buy.FX.Preceding || buy.FX.ObservedDate != dt(t, "2025-02-07") || !slices.Contains(buy.Reasons, cite.FXPrecedingDay) {
		t.Errorf("buy: %+v, fx %+v; want Friday's 1.43 with R11.FX.PRECEDING_DAY", buy, buy.FX)
	}
}

// A missing rate stops the computation and names the event.
func TestForeignTradeWithoutRate(t *testing.T) {
	in := usdJournal + usdTrade("buy", "2025-02-11", "10", "100", "0")
	_, err := Compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-02-07=1.4300", "2025-02-10=1.4400"))
	if !cite.IsCode(err, cite.ErrRateNotCovered) || !strings.Contains(err.Error(), "seq 6") {
		t.Errorf("after coverage: err = %v, want %s naming seq 6", err, cite.ErrRateNotCovered)
	}
	if _, err := Compute(load(t, in), dt(t, "2025-12-31"), nil); !cite.IsCode(err, cite.ErrSeriesMissing) {
		t.Errorf("no rates files: err = %v, want %s", err, cite.ErrSeriesMissing)
	}
}

// Decision 0033: a foreign distribution is translated on its payment date,
// and a return of capital also cites the known limitation on that date.
func TestForeignDistributionsAtPaymentDate(t *testing.T) {
	rates := usdRates(t, "2025-01-06=1.4300", "2025-03-31=1.3500", "2025-04-15=1.4500")
	in := usdJournal + usdTrade("buy", "2025-01-06", "10", "100", "0") +
		`{"kind":"return_of_capital","security":"S1","record_date":"2025-03-31","per_unit":"1","currency":"USD","payment_date":"2025-04-15"}` + "\n" +
		`{"kind":"reinvested_distribution","account":"A1","security":"S1","record_date":"2025-03-31","units":"1","amount":"20","currency":"USD","payment_date":"2025-04-15"}` + "\n"
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), rates)
	if err != nil {
		t.Fatal(err)
	}
	rows := onlyPool(t, res).Rows
	roc, re := rows[1], rows[2]
	if roc.ACBDelta.String() != "-14.5" || roc.FX.LegDate != dt(t, "2025-04-15") || !slices.Contains(roc.Reasons, cite.FXROCDateLimitation) {
		t.Errorf("return of capital: %+v, fx %+v; want -14.5 at the payment-date rate, citing the limitation", roc, roc.FX)
	}
	if re.ACBDelta.String() != "29" || re.FX.LegDate != dt(t, "2025-04-15") || slices.Contains(re.Reasons, cite.FXROCDateLimitation) {
		t.Errorf("reinvested distribution: %+v, fx %+v; want 29 at the payment-date rate", re, re.FX)
	}
}

// Until the currency gains exist (tasks D4-D5), a summary of a year with
// foreign amounts would be incomplete, so it is refused.
func TestSummaryOfForeignYearRefused(t *testing.T) {
	in := usdJournal + usdTrade("buy", "2025-02-03", "10", "100", "0")
	_, err := Summarize(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-02-03=1.3"), "T1", 2025)
	if !cite.IsCode(err, cite.ErrNonCAD) {
		t.Errorf("err = %v, want %s", err, cite.ErrNonCAD)
	}
}
