package event

import (
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/money"
)

func d(t *testing.T, s string) date.Date {
	t.Helper()
	v, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func amt(t *testing.T, s string) money.Amount {
	t.Helper()
	v, err := money.ParseAmount(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func qty(t *testing.T, s string) money.Quantity {
	t.Helper()
	v, err := money.ParseQuantity(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func validBuy(t *testing.T) Buy {
	return Buy{
		Trade: Trade{
			Account: "A1", Security: "S1",
			TradeDate: d(t, "2025-02-03"), SettlementDate: d(t, "2025-02-04"),
			Quantity: qty(t, "100"), Commission: amt(t, "10"), Currency: "CAD",
		},
		Cost: amt(t, "1000"),
	}
}

func validSell(t *testing.T) Sell {
	return Sell{
		Trade: Trade{
			Account: "A1", Security: "S1",
			TradeDate: d(t, "2025-08-05"), SettlementDate: d(t, "2025-08-06"),
			Quantity: qty(t, "100"), Commission: amt(t, "15"), Currency: "CAD",
		},
		Proceeds: amt(t, "1300"),
	}
}

func wantCode(t *testing.T, name string, err error, code cite.ErrorCode) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: no error, want %s", name, code)
		return
	}
	if !cite.IsCode(err, code) {
		t.Errorf("%s: err = %v, want %s", name, err, code)
	}
}

func TestValidEvents(t *testing.T) {
	events := []Event{
		DefineTaxpayer{ID: "T1"},
		DefineTaxpayer{ID: "T2", SpouseOf: "T1"},
		DefineAccount{ID: "A1", Taxpayer: "T1", Type: AccountTaxable},
		DefineSecurity{ID: "S1", Issuer: "Example Corp", Class: "common", Ticker: "EXA", Currency: "CAD"},
		TickerChange{Security: "S1", Date: d(t, "2025-03-01"), NewTicker: "EXB"},
		Classify{Security: "S1", Classification: Capital},
		validBuy(t),
		validSell(t),
		RegisteredRepurchaseDeclaration{Sale: 7, Quantity: qty(t, "0")},
		Reversal{Target: 3},
	}
	for _, e := range events {
		if err := e.Validate(); err != nil {
			t.Errorf("%s: unexpected error %v", e.Kind(), err)
		}
	}
}

func TestKinds(t *testing.T) {
	want := []Kind{
		KindDefineTaxpayer, KindDefineAccount, KindDefineSecurity, KindTickerChange,
		KindClassify, KindBuy, KindSell, KindRegisteredRepurchaseDeclaration, KindReversal,
		KindReturnOfCapital, KindReinvestedDistribution, KindSplit, KindFractionalCash,
		KindOpeningPool, KindOpeningLossBalance, KindFXConversion, KindForeignCashReceipt,
		KindForeignCashPayment, KindForeignCashTransfer, KindOpeningForeignCash, KindT3Slip,
		KindReorganization, KindElectedTransfer, KindSpinOff, KindSpinOffElection, KindRolloverElectionOut,
		KindAttestAccountLocation, KindAttestSecuritySFP,
	}
	got := Kinds()
	if len(got) != len(want) {
		t.Fatalf("Kinds() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Kinds()[%d] = %s, want %s", i, got[i], want[i])
		}
		if err := CheckKind(string(want[i])); err != nil {
			t.Errorf("CheckKind(%s): %v", want[i], err)
		}
	}
}

func TestInvalidIDs(t *testing.T) {
	for _, id := range []string{"", " ", "has space", "-leading", "x/y", string(make([]byte, 65))} {
		wantCode(t, "taxpayer id "+id, DefineTaxpayer{ID: TaxpayerID(id)}.Validate(), cite.ErrInvalidEvent)
	}
	wantCode(t, "spouse of self", DefineTaxpayer{ID: "T1", SpouseOf: "T1"}.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "spouse bad id", DefineTaxpayer{ID: "T1", SpouseOf: "bad id"}.Validate(), cite.ErrInvalidEvent)
}

func TestAccountValidation(t *testing.T) {
	wantCode(t, "missing taxpayer", DefineAccount{ID: "A1", Type: AccountTaxable}.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "missing type", DefineAccount{ID: "A1", Taxpayer: "T1"}.Validate(), cite.ErrInvalidEvent)
	// Registered accounts are out of v0.1-core scope (decision 0001).
	for _, typ := range []AccountType{"tfsa", "rrsp", "rrif"} {
		wantCode(t, "registered "+string(typ), DefineAccount{ID: "A1", Taxpayer: "T1", Type: typ}.Validate(), cite.ErrUnsupportedEvent)
	}
	wantCode(t, "unknown type", DefineAccount{ID: "A1", Taxpayer: "T1", Type: "margin-ish"}.Validate(), cite.ErrInvalidEvent)
}

func TestSecurityValidation(t *testing.T) {
	ok := DefineSecurity{ID: "S1", Issuer: "X", Class: "common", Ticker: "X", Currency: "CAD"}
	missingIssuer, missingClass, missingCcy, lowercase := ok, ok, ok, ok
	missingIssuer.Issuer = ""
	missingClass.Class = ""
	missingCcy.Currency = ""
	lowercase.Currency = "usd"
	wantCode(t, "missing issuer", missingIssuer.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "missing class", missingClass.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "missing currency", missingCcy.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "lowercase currency", lowercase.Validate(), cite.ErrInvalidEvent)
	yes := true
	usd := ok
	usd.Currency, usd.SpecifiedForeignProperty = "USD", &yes
	if err := usd.Validate(); err != nil {
		t.Errorf("USD security attested as foreign property: %v", err)
	}
	noTicker := ok
	noTicker.Ticker = ""
	if err := noTicker.Validate(); err != nil {
		t.Errorf("ticker is a display label and optional: %v", err)
	}
}

func TestTickerChangeValidation(t *testing.T) {
	wantCode(t, "no date", TickerChange{Security: "S1", NewTicker: "X"}.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "no ticker", TickerChange{Security: "S1", Date: d(t, "2025-01-01")}.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "no security", TickerChange{Date: d(t, "2025-01-01"), NewTicker: "X"}.Validate(), cite.ErrInvalidEvent)
}

func TestClassifyValidation(t *testing.T) {
	wantCode(t, "missing classification", Classify{Security: "S1"}.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "bad classification", Classify{Security: "S1", Classification: "trading"}.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "missing security", Classify{Classification: Business}.Validate(), cite.ErrInvalidEvent)
}

func TestTradeValidation(t *testing.T) {
	type mut func(*Buy)
	buyCases := map[string]struct {
		m    mut
		code cite.ErrorCode
	}{
		"missing account":      {func(b *Buy) { b.Account = "" }, cite.ErrInvalidEvent},
		"missing security":     {func(b *Buy) { b.Security = "" }, cite.ErrInvalidEvent},
		"missing trade date":   {func(b *Buy) { b.TradeDate = date.Date{} }, cite.ErrInvalidEvent},
		"missing settlement":   {func(b *Buy) { b.SettlementDate = date.Date{} }, cite.ErrInvalidEvent},
		"settles before trade": {func(b *Buy) { b.SettlementDate = d(t, "2025-02-02") }, cite.ErrInvalidEvent},
		"zero quantity":        {func(b *Buy) { b.Quantity = money.Quantity{} }, cite.ErrInvalidEvent},
		"missing currency":     {func(b *Buy) { b.Currency = "" }, cite.ErrInvalidEvent},
		"lowercase currency":   {func(b *Buy) { b.Currency = "usd" }, cite.ErrInvalidEvent},
		"four-letter currency": {func(b *Buy) { b.Currency = "USDT" }, cite.ErrInvalidEvent},
		"bad override":         {func(b *Buy) { b.Classification = "trading" }, cite.ErrInvalidEvent},
	}
	for name, c := range buyCases {
		b := validBuy(t)
		c.m(&b)
		wantCode(t, "buy "+name, b.Validate(), c.code)
	}
	override := validBuy(t)
	override.Classification = Business
	if err := override.Validate(); err != nil {
		t.Errorf("per-event override is allowed (decision 0005): %v", err)
	}

	s := validSell(t)
	s.Quantity = money.Quantity{}
	wantCode(t, "sell zero quantity", s.Validate(), cite.ErrInvalidEvent)
	s = validSell(t)
	s.Currency = "EUR"
	if err := s.Validate(); err != nil {
		t.Errorf("sell in EUR: %v", err)
	}
	s = validSell(t)
	s.SettlementDate = d(t, "2025-08-04")
	wantCode(t, "sell settles before trade", s.Validate(), cite.ErrInvalidEvent)
}

func TestDeclarationAndReversalValidation(t *testing.T) {
	wantCode(t, "declaration without sale", RegisteredRepurchaseDeclaration{Quantity: qty(t, "1")}.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "reversal without target", Reversal{}.Validate(), cite.ErrInvalidEvent)
	wantCode(t, "reversal negative target", Reversal{Target: -1}.Validate(), cite.ErrInvalidEvent)
}

// Every 04 §4 event type outside v0.1-core is rejected by name, never
// silently mis-treated (04 §4 extension boundaries; decision 0001).
func TestOutOfScopeKindsRejectedByName(t *testing.T) {
	deferred := []string{
		"drip", "consolidation",
		"rollover_51", "rollover_85_1", "rollover_86", "rollover_87", "rollover_85",
		"option_buy", "option_write", "option_exercise", "option_expiry",
		"option_assignment", "worthless_shares_election",
		"gift", "spousal_rollover", "death", "emigration", "reserve",
		"employee_shares", "flow_through_shares", "partnership_interest", "segregated_fund",
		"transfer",
	}
	for _, k := range deferred {
		err := CheckKind(k)
		wantCode(t, k, err, cite.ErrUnsupportedEvent)
		if err != nil && !strings.Contains(err.Error(), k) {
			t.Errorf("error for %s does not name it: %v", k, err)
		}
	}
	wantCode(t, "unknown", CheckKind("teleport"), cite.ErrUnsupportedEvent)
}

func TestEventsAreValueTypes(t *testing.T) {
	b := validBuy(t)
	c := b
	c.Quantity = qty(t, "1")
	if b.Quantity.Exact() != "100" {
		t.Error("copy aliasing")
	}
}

func signed(t *testing.T, s string) money.Amount {
	t.Helper()
	v, err := money.ParseSignedAmount(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDistributionAndOpeningEvents(t *testing.T) {
	valid := []Event{
		ReturnOfCapital{Security: "S1", RecordDate: d(t, "2025-03-31"), PerUnit: amt(t, "0.5"), Currency: "CAD"},
		ReturnOfCapital{Security: "S1", RecordDate: d(t, "2025-03-31"), PerUnit: signed(t, "-0.25"), Currency: "CAD",
			PaymentDate: d(t, "2025-04-15")},
		ReinvestedDistribution{Account: "A1", Security: "S1", RecordDate: d(t, "2025-12-31"),
			Units: qty(t, "10"), Amount: amt(t, "200"), Currency: "CAD"},
		Split{Security: "S1", Date: d(t, "2025-06-25"), New: qty(t, "2"), Old: qty(t, "1")},
		FractionalCash{Account: "A1", Security: "S1", Date: d(t, "2025-07-02"), Proceeds: amt(t, "4.10"), Currency: "CAD"},
		OpeningPool{Taxpayer: "T1", Security: "S1", Date: d(t, "2024-12-31"), Units: qty(t, "100"),
			ACB: amt(t, "1000"), Attestation: "2024 broker statements, ACB recomputed by hand"},
		OpeningLossBalance{Taxpayer: "T1", Year: 2023, Amount: amt(t, "500")},
	}
	for _, e := range valid {
		if err := e.Validate(); err != nil {
			t.Errorf("%s: %v", e.Kind(), err)
		}
	}

	invalid := map[string]Event{
		"ROC zero per unit":      ReturnOfCapital{Security: "S1", RecordDate: d(t, "2025-03-31"), Currency: "CAD"},
		"ROC no record date":     ReturnOfCapital{Security: "S1", PerUnit: amt(t, "1"), Currency: "CAD"},
		"ROC pays before record": ReturnOfCapital{Security: "S1", RecordDate: d(t, "2025-03-31"), PerUnit: amt(t, "1"), Currency: "CAD", PaymentDate: d(t, "2025-03-30")},
		"reinvest zero units":    ReinvestedDistribution{Account: "A1", Security: "S1", RecordDate: d(t, "2025-12-31"), Amount: amt(t, "1"), Currency: "CAD"},
		"split zero side":        Split{Security: "S1", Date: d(t, "2025-06-25"), New: qty(t, "2")},
		"split 1:1":              Split{Security: "S1", Date: d(t, "2025-06-25"), New: qty(t, "3"), Old: qty(t, "3")},
		"fractional no date":     FractionalCash{Account: "A1", Security: "S1", Proceeds: amt(t, "1"), Currency: "CAD"},
		"opening no attestation": OpeningPool{Taxpayer: "T1", Security: "S1", Date: d(t, "2024-12-31"), Units: qty(t, "1"), ACB: amt(t, "1")},
		"opening zero units":     OpeningPool{Taxpayer: "T1", Security: "S1", Date: d(t, "2024-12-31"), ACB: amt(t, "1"), Attestation: "x"},
		"loss balance zero":      OpeningLossBalance{Taxpayer: "T1", Year: 2023},
		"loss balance no year":   OpeningLossBalance{Taxpayer: "T1", Amount: amt(t, "1")},
	}
	for name, e := range invalid {
		wantCode(t, name, e.Validate(), cite.ErrInvalidEvent)
	}
}

// Decision 0033: a foreign-currency distribution is translated on its
// payment date, so it must carry one. CAD distributions need not.
func TestForeignDistributionNeedsPaymentDate(t *testing.T) {
	roc := ReturnOfCapital{Security: "S1", RecordDate: d(t, "2025-03-31"), PerUnit: amt(t, "1"), Currency: "USD"}
	wantCode(t, "USD ROC without payment date", roc.Validate(), cite.ErrInvalidEvent)
	roc.PaymentDate = d(t, "2025-04-15")
	if err := roc.Validate(); err != nil {
		t.Errorf("USD ROC with payment date: %v", err)
	}

	re := ReinvestedDistribution{Account: "A1", Security: "S1", RecordDate: d(t, "2025-12-31"),
		Units: qty(t, "2"), Amount: amt(t, "150"), Currency: "USD"}
	wantCode(t, "USD reinvestment without payment date", re.Validate(), cite.ErrInvalidEvent)
	re.PaymentDate = d(t, "2025-12-30")
	wantCode(t, "USD reinvestment paid before record", re.Validate(), cite.ErrInvalidEvent)
	re.PaymentDate = d(t, "2026-01-15")
	if err := re.Validate(); err != nil {
		t.Errorf("USD reinvestment with payment date: %v", err)
	}
}

func TestAccountLocation(t *testing.T) {
	for _, loc := range []AccountLocation{"", InCanada, OutsideCanada} {
		if err := (DefineAccount{ID: "A1", Taxpayer: "T1", Type: AccountTaxable, Location: loc}).Validate(); err != nil {
			t.Errorf("location %q: %v", loc, err)
		}
	}
	wantCode(t, "unknown location", DefineAccount{ID: "A1", Taxpayer: "T1", Type: AccountTaxable, Location: "abroad"}.Validate(), cite.ErrInvalidEvent)
}

func TestForeignCashEvents(t *testing.T) {
	cash := ForeignCash{Account: "A1", Date: d(t, "2025-03-14"), Currency: "USD", Amount: amt(t, "42.5"), Note: "dividend"}
	valid := []Event{
		FXConversion{Account: "A1", Date: d(t, "2025-02-03"), FromCurrency: "CAD", FromAmount: amt(t, "1370"), ToCurrency: "USD", ToAmount: amt(t, "1000")},
		FXConversion{Account: "A1", Date: d(t, "2025-02-03"), FromCurrency: "USD", FromAmount: amt(t, "1000"), ToCurrency: "EUR", ToAmount: amt(t, "910")},
		ForeignCashReceipt{ForeignCash: cash},
		ForeignCashPayment{ForeignCash: cash},
		ForeignCashTransfer{FromAccount: "A1", ToAccount: "A2", Date: d(t, "2025-05-01"), Currency: "USD", Amount: amt(t, "500")},
		OpeningForeignCash{Account: "A1", Date: d(t, "2024-12-31"), Currency: "USD", Amount: amt(t, "2000"), ACB: amt(t, "2650"), Attestation: "statements"},
	}
	for _, e := range valid {
		if err := e.Validate(); err != nil {
			t.Errorf("%s: %v", e.Kind(), err)
		}
	}

	cadCash, zeroCash, undated := cash, cash, cash
	cadCash.Currency = "CAD"
	zeroCash.Amount = money.Amount{}
	undated.Date = date.Date{}
	invalid := map[string]Event{
		"conversion same currency": FXConversion{Account: "A1", Date: d(t, "2025-02-03"), FromCurrency: "USD", FromAmount: amt(t, "1"), ToCurrency: "USD", ToAmount: amt(t, "1")},
		"conversion zero amount":   FXConversion{Account: "A1", Date: d(t, "2025-02-03"), FromCurrency: "CAD", FromAmount: amt(t, "1"), ToCurrency: "USD"},
		"conversion bad currency":  FXConversion{Account: "A1", Date: d(t, "2025-02-03"), FromCurrency: "C$", FromAmount: amt(t, "1"), ToCurrency: "USD", ToAmount: amt(t, "1")},
		"receipt in CAD":           ForeignCashReceipt{ForeignCash: cadCash},
		"payment of zero":          ForeignCashPayment{ForeignCash: zeroCash},
		"receipt with no date":     ForeignCashReceipt{ForeignCash: undated},
		"transfer to itself":       ForeignCashTransfer{FromAccount: "A1", ToAccount: "A1", Date: d(t, "2025-05-01"), Currency: "USD", Amount: amt(t, "1")},
		"transfer of CAD":          ForeignCashTransfer{FromAccount: "A1", ToAccount: "A2", Date: d(t, "2025-05-01"), Currency: "CAD", Amount: amt(t, "1")},
		"opening no attestation":   OpeningForeignCash{Account: "A1", Date: d(t, "2024-12-31"), Currency: "USD", Amount: amt(t, "1"), ACB: amt(t, "1")},
		"opening of CAD":           OpeningForeignCash{Account: "A1", Date: d(t, "2024-12-31"), Currency: "CAD", Amount: amt(t, "1"), ACB: amt(t, "1"), Attestation: "x"},
	}
	for name, e := range invalid {
		wantCode(t, name, e.Validate(), cite.ErrInvalidEvent)
	}
}
