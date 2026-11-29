package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/ledger"
)

func openingUSD(amount, acb string) string {
	return `{"kind":"opening_foreign_cash","account":"A1","date":"2024-12-31","currency":"USD","amount":"` + amount + `","acb":"` + acb + `","attestation":"statements"}` + "\n"
}

func conversion(date, from, fromAmount, to, toAmount string) string {
	return `{"kind":"fx_conversion","account":"A1","date":"` + date + `","from_currency":"` + from + `","from_amount":"` + fromAmount +
		`","to_currency":"` + to + `","to_amount":"` + toAmount + `"}` + "\n"
}

func cashPool(t *testing.T, res *ledger.Result, currency string) ledger.CashPool {
	t.Helper()
	for _, c := range res.Cash {
		if c.Currency == currency {
			return c
		}
	}
	t.Fatalf("no %s cash pool in %+v", currency, res.Cash)
	return ledger.CashPool{}
}

// Paying for a USD purchase disposes of USD, and a USD sale acquires it
// (05 rule 11 design fact 2). US$1,010 held at a cost of $1,262.50 is spent
// when worth $1,313: a currency gain of $50.50. The sale leaves US$1,190
// costing $1,666.
func TestTradesMoveForeignCash(t *testing.T) {
	in := defs + openingUSD("1010", "1262.5") +
		usdTrade("buy", "2025-02-03", "100", "1000", "10") + usdTrade("sell", "2025-08-05", "100", "1200", "10")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-02-03=1.3000", "2025-08-05=1.4000"))
	if err != nil {
		t.Fatal(err)
	}
	usd := cashPool(t, res, "USD")
	if len(usd.Rows) != 3 {
		t.Fatalf("rows = %+v, want opening, spend, receipt", usd.Rows)
	}
	spend, received := usd.Rows[1], usd.Rows[2]
	if d := spend.Disposition; spend.UnitsOut.String() != "1010" || d.Proceeds.String() != "1313" || d.ACBAllocated.String() != "1262.5" ||
		d.GainLoss.String() != "50.5" || !slices.Contains(spend.Reasons, cite.CashGain) {
		t.Errorf("spend: %+v %+v; want US$1,010 disposed for $1,313, gain $50.50", spend, spend.Disposition)
	}
	if received.UnitsIn.String() != "1190" || received.ACBDelta.String() != "1666" || received.FX == nil {
		t.Errorf("sale proceeds: %+v; want US$1,190 acquired at $1,666", received)
	}
	if usd.Units.String() != "1190" || usd.ACB.String() != "1666" {
		t.Errorf("pool: %s / %s, want 1190 / 1666", usd.Units, usd.ACB)
	}
}

// Decision 0027: to or from CAD, the actual CAD is the cost or proceeds;
// between two foreign currencies, the given-up side's CAD value at the
// day's rate is both its proceeds and the new currency's cost.
func TestConversions(t *testing.T) {
	in := defs +
		conversion("2025-02-03", "CAD", "1370", "USD", "1000") +
		conversion("2025-03-03", "USD", "400", "CAD", "560") +
		conversion("2025-04-01", "USD", "600", "EUR", "550")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-04-01=1.4000"))
	if err != nil {
		t.Fatal(err)
	}
	usd, eur := cashPool(t, res, "USD"), cashPool(t, res, "EUR")
	bought, sold, swapped := usd.Rows[0], usd.Rows[1], usd.Rows[2]
	if bought.ACBDelta.String() != "1370" || bought.FX != nil || !slices.Contains(bought.Reasons, cite.CashActualCAD) {
		t.Errorf("CAD to USD: %+v; want cost 1370, actual CAD, no rate", bought)
	}
	if d := sold.Disposition; d.Proceeds.String() != "560" || d.ACBAllocated.String() != "548" || d.GainLoss.String() != "12" || sold.FX != nil {
		t.Errorf("USD to CAD: %+v; want proceeds 560, ACB 548, gain 12", d)
	}
	if d := swapped.Disposition; d.Proceeds.String() != "840" || d.ACBAllocated.String() != "822" || d.GainLoss.String() != "18" || swapped.FX == nil {
		t.Errorf("USD to EUR, USD side: %+v; want proceeds 840 at 1.40, ACB 822, gain 18", d)
	}
	if e := eur.Rows[0]; e.UnitsIn.String() != "550" || e.ACBDelta.String() != "840" || e.FX == nil || e.FX.Currency != "USD" {
		t.Errorf("USD to EUR, EUR side: %+v; want EUR 550 at a cost of 840 from the USD rate", e)
	}
}

// Decision 0028: a currency loss is reported with no superficial-loss test,
// even when the same currency is bought back within 30 days and held, and
// the row says so.
func TestCurrencyLossNotTestedUnderRule4(t *testing.T) {
	payment := `{"kind":"foreign_cash_payment","account":"A1","date":"2025-03-03","currency":"USD","amount":"1000","note":"withdrawal"}` + "\n"
	in := defs + openingUSD("1000", "1400") + payment + conversion("2025-03-10", "CAD", "1310", "USD", "1000")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-03-03=1.3000"))
	if err != nil {
		t.Fatal(err)
	}
	loss := cashPool(t, res, "USD").Rows[1]
	d := loss.Disposition
	if d.GainLoss.String() != "-100" || d.Allowed.String() != "-100" || !d.Denied.IsZero() ||
		!slices.Contains(loss.Reasons, cite.CashRule4NotApplied) || loss.Note != "withdrawal" {
		t.Errorf("loss: %+v %+v; want -100 allowed in full, citing the limitation", loss, d)
	}
}

// Decision 0034: a transfer between the taxpayer's own accounts changes
// nothing in the pool and uses no rate.
func TestTransferIsNotADisposition(t *testing.T) {
	a2 := `{"kind":"define_account","id":"A2","taxpayer":"T1","type":"taxable","location":"foreign"}` + "\n"
	move := func(amount string) string {
		return `{"kind":"foreign_cash_transfer","from_account":"A1","to_account":"A2","date":"2025-05-01","currency":"USD","amount":"` + amount + `"}` + "\n"
	}
	res, err := Compute(load(t, defs+a2+openingUSD("1000", "1400")+move("600")), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	usd := cashPool(t, res, "USD")
	tr := usd.Rows[1]
	if tr.Disposition != nil || tr.FX != nil || !tr.ACBDelta.IsZero() || tr.UnitsAfter.String() != "1000" || tr.ACBAfter.String() != "1400" ||
		!slices.Contains(tr.Reasons, cite.CashTransfer) || tr.Note != "A1 to A2" {
		t.Errorf("transfer: %+v; want no change, no rate, R11.CASH.TRANSFER", tr)
	}
	if _, err := Compute(load(t, defs+a2+openingUSD("1000", "1400")+move("1001")), dt(t, "2025-12-31"), nil); !cite.IsCode(err, cite.ErrInsufficientCash) {
		t.Errorf("transfer of more than held: err = %v, want %s", err, cite.ErrInsufficientCash)
	}
}

// Spending foreign cash the taxpayer does not hold is refused, naming what
// is missing; the engine never invents the cash.
func TestInsufficientForeignCash(t *testing.T) {
	_, err := Compute(load(t, defs+usdTrade("buy", "2025-02-03", "10", "100", "0")), dt(t, "2025-12-31"), usdRates(t, "2025-02-03=1.3"))
	if !cite.IsCode(err, cite.ErrInsufficientCash) || !strings.Contains(err.Error(), "opening balance") {
		t.Errorf("err = %v, want %s suggesting the missing event", err, cite.ErrInsufficientCash)
	}
}

func TestOpeningCashMustComeFirst(t *testing.T) {
	late := strings.Replace(openingUSD("1000", "1400"), "2024-12-31", "2025-02-01", 1)
	in := defs + conversion("2025-01-15", "CAD", "130", "USD", "100") + late
	if _, err := Compute(load(t, in), dt(t, "2025-12-31"), nil); !cite.IsCode(err, cite.ErrOpeningNotFirst) {
		t.Errorf("err = %v, want %s", err, cite.ErrOpeningNotFirst)
	}
}

// The cash a foreign return of capital pays out is acquired at the
// payment-date value (decision 0033). A negative one pays nothing.
func TestReturnOfCapitalCash(t *testing.T) {
	in := usdJournal + usdTrade("buy", "2025-01-06", "10", "100", "0") +
		`{"kind":"return_of_capital","security":"S1","record_date":"2025-03-31","per_unit":"1","currency":"USD","payment_date":"2025-04-15"}` + "\n" +
		`{"kind":"return_of_capital","security":"S1","record_date":"2025-06-30","per_unit":"-0.5","currency":"USD","payment_date":"2025-07-15"}` + "\n"
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-01-06=1.43", "2025-04-15=1.45", "2025-07-15=1.37"))
	if err != nil {
		t.Fatal(err)
	}
	rows := cashPool(t, res, "USD").Rows
	if len(rows) != 3 || rows[2].UnitsIn.String() != "10" || rows[2].ACBDelta.String() != "14.5" {
		t.Errorf("rows: %+v; want opening, spend, then US$10 acquired at $14.50 and nothing for the negative ROC", rows)
	}
}

// A business-classified trade in a foreign currency would move cash in or
// out of the capital cash pool, and 05 does not say how; it is refused.
func TestBusinessForeignTradeRefused(t *testing.T) {
	business := strings.Replace(usdTrade("buy", "2025-02-03", "10", "100", "0"), `"currency":"USD"}`, `"currency":"USD","classification":"business"}`, 1)
	in := usdJournal + business
	if _, err := Compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-02-03=1.3")); !cite.IsCode(err, cite.ErrBusinessForeignCash) {
		t.Errorf("err = %v, want %s", err, cite.ErrBusinessForeignCash)
	}
}

// A foreign purchase that costs nothing (cost and commission both zero, for
// example shares received free) spends no cash: no cash row, no pool, and no
// division by an empty pool (PR #5 review).
func TestZeroCostForeignBuySpendsNoCash(t *testing.T) {
	res, err := Compute(load(t, defs+usdTrade("buy", "2025-02-03", "10", "0", "0")), dt(t, "2025-12-31"), usdRates(t, "2025-02-03=1.3"))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Cash) != 0 {
		t.Errorf("cash = %+v, want none", res.Cash)
	}
}

// Opening balances may be entered for several accounts, as long as they come
// before any other activity in the pool (decision 0038).
func TestSeveralOpeningBalances(t *testing.T) {
	a2 := `{"kind":"define_account","id":"A2","taxpayer":"T1","type":"taxable"}` + "\n"
	cashIn := func(account string) string {
		return strings.Replace(openingUSD("500", "650"), `"account":"A1"`, `"account":"`+account+`"`, 1)
	}
	sharesIn := func(account string) string {
		return `{"kind":"opening_pool","taxpayer":"T1","account":"` + account + `","security":"S1","date":"2024-12-31","units":"10","acb":"100","attestation":"statements"}` + "\n"
	}
	res, err := Compute(load(t, defs+a2+cashIn("A1")+cashIn("A2")+sharesIn("A1")+sharesIn("A2")), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if usd := cashPool(t, res, "USD"); usd.Units.String() != "1000" || usd.ACB.String() != "1300" {
		t.Errorf("cash pool %s / %s, want 1000 / 1300", usd.Units, usd.ACB)
	}
	if p := res.Pools[0]; p.Units.String() != "20" || p.ACB.String() != "200" {
		t.Errorf("share pool %s / %s, want 20 / 200", p.Units, p.ACB)
	}
}
