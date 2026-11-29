package engine

import (
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/ledger"
)

// t1135Journal defines T1 with a Canadian account A1 and a foreign account
// A2, and S1 with the given specified_foreign_property attestation ("" for
// none). Opening events follow.
func t1135Journal(sfp string, rest ...string) string {
	attest := ""
	if sfp != "" {
		attest = `,"specified_foreign_property":` + sfp
	}
	return `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable","location":"canada"}
{"kind":"define_account","id":"A2","taxpayer":"T1","type":"taxable","location":"foreign"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","currency":"USD"` + attest + `}
{"kind":"classify","security":"S1","classification":"capital"}
` + strings.Join(rest, "")
}

func openingShares(account, acb string) string {
	acct := ""
	if account != "" {
		acct = `"account":"` + account + `",`
	}
	return `{"kind":"opening_pool","taxpayer":"T1",` + acct + `"security":"S1","date":"2024-12-31","units":"100","acb":"` + acb + `","attestation":"statements"}` + "\n"
}

func openingCash(account, amount, acb string) string {
	return `{"kind":"opening_foreign_cash","account":"` + account + `","date":"2024-12-31","currency":"USD","amount":"` + amount + `","acb":"` + acb + `","attestation":"statements"}` + "\n"
}

func t1135Of(t *testing.T, in string) (*ledger.T1135Flag, *ledger.Refusal) {
	t.Helper()
	sum, err := Summarize(load(t, in), dt(t, "2025-12-31"), nil, "T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	return sum.T1135, sum.T1135Refused
}

// 05 rule 13: more than $100,000 at any time triggers the form; exactly
// $100,000 does not; $250,000 or more requires Part B (decision 0030).
func TestT1135Thresholds(t *testing.T) {
	for _, c := range []struct{ acb, part string }{
		{"100000", ""}, {"100000.01", "A or B"}, {"249999.99", "A or B"}, {"250000", "B required"},
	} {
		flag, refused := t1135Of(t, t1135Journal("true", openingShares("A1", c.acb)))
		if refused != nil || flag == nil {
			t.Fatalf("ACB %s: flag %+v, refused %+v", c.acb, flag, refused)
		}
		if flag.MaxCostAmount.String() != c.acb || flag.Required != (c.part != "") || flag.Part != c.part {
			t.Errorf("ACB %s: %+v; want required=%v part %q", c.acb, flag, c.part != "", c.part)
		}
	}
}

// A security that is not foreign property in itself counts only where it
// is held outside Canada; foreign cash likewise (decision 0030).
func TestT1135Location(t *testing.T) {
	for _, c := range []struct {
		name, in, cost string
	}{
		{"shares in Canada", t1135Journal("false", openingShares("A1", "120000")), "0"},
		{"shares abroad", t1135Journal("false", openingShares("A2", "120000")), "120000"},
		{"cash in Canada", t1135Journal("false", openingCash("A1", "80000", "110000")), "0"},
		{"cash abroad", t1135Journal("false", openingCash("A2", "80000", "110000")), "110000"},
	} {
		flag, refused := t1135Of(t, c.in)
		if refused != nil || flag == nil || flag.MaxCostAmount.String() != c.cost {
			t.Errorf("%s: flag %+v, refused %+v; want cost %s", c.name, flag, refused, c.cost)
		}
	}
}

// Decision 0034: moving USD from a Canadian to a foreign account raises the
// cost amount, with no disposition, from the transfer date.
func TestT1135TransferChangesLocation(t *testing.T) {
	transfer := `{"kind":"foreign_cash_transfer","from_account":"A1","to_account":"A2","date":"2025-06-02","currency":"USD","amount":"60000"}` + "\n"
	flag, refused := t1135Of(t, t1135Journal("false", openingCash("A1", "80000", "120000"), transfer))
	if refused != nil || flag == nil || flag.MaxCostAmount.String() != "90000" || flag.FirstReached != dt(t, "2025-06-02") || flag.Required {
		t.Errorf("flag %+v, refused %+v; want 90000 (3/4 of the cost) from 2025-06-02, not required", flag, refused)
	}
}

// Decision 0038: the year's figure is the largest in effect at any time,
// including what was carried in, even if sold before year end (05 rule
// 13's example).
func TestT1135CountsHoldingsSoldDuringTheYear(t *testing.T) {
	sell := `{"kind":"sell","account":"A1","security":"S1","trade_date":"2025-06-02","settlement_date":"2025-06-02","quantity":"100","proceeds":"120000","commission":"0","currency":"CAD"}` + "\n"
	flag, _ := t1135Of(t, t1135Journal("true", openingShares("A1", "110000"), sell))
	if flag == nil || !flag.Required || flag.MaxCostAmount.String() != "110000" || flag.FirstReached != dt(t, "2025-01-01") {
		t.Errorf("flag %+v; want required at 110000, in effect from 2025-01-01", flag)
	}
}

func TestT1135Refusals(t *testing.T) {
	for _, c := range []struct {
		name, in string
		code     cite.ErrorCode
		mention  string
	}{
		{"security not attested", t1135Journal("", openingShares("A1", "1000")), cite.ErrSFPUndeclared, "S1"},
		{"opening position without account", t1135Journal("false", openingShares("", "1000")), cite.ErrLocationUndeclared, "(opening position)"},
		{"business property abroad", strings.Replace(t1135Journal("true", openingShares("A1", "1000")), `"classification":"capital"`, `"classification":"business"`, 1), cite.ErrBusinessProperty, "S1"},
	} {
		flag, refused := t1135Of(t, c.in)
		if flag != nil || refused == nil || refused.Code != c.code || !strings.Contains(refused.Message, c.mention) {
			t.Errorf("%s: flag %+v, refused %+v; want %s naming %s", c.name, flag, refused, c.code, c.mention)
		}
	}
	unlocated := strings.Replace(t1135Journal("false", openingCash("A1", "10", "13")), `,"location":"canada"`, ``, 1)
	if _, refused := t1135Of(t, unlocated); refused == nil || refused.Code != cite.ErrLocationUndeclared || !strings.Contains(refused.Message, "account A1") {
		t.Errorf("cash in an account without location: refused %+v, want %s naming account A1", refused, cite.ErrLocationUndeclared)
	}
}

// Decision 0038 point 1: a CAD-only journal gets no T1135 block at all.
func TestT1135AbsentForCADOnlyJournal(t *testing.T) {
	flag, refused := t1135Of(t, defs+trade("buy", "2025-02-03", "10", "100"))
	if flag != nil || refused != nil {
		t.Errorf("flag %+v, refused %+v; want neither", flag, refused)
	}
}

// Decision 0038 point 3: a foreign return of capital's cash goes to each
// account by the units it held on the record date.
func TestT1135ReturnOfCapitalCashByAccount(t *testing.T) {
	rates := usdRates(t, "2025-02-03=1.30", "2025-04-15=1.40")
	buyIn := func(account string) string {
		return strings.Replace(usdTrade("buy", "2025-02-03", "50", "500", "0"), `"account":"A1"`, `"account":"`+account+`"`, 1)
	}
	roc := `{"kind":"return_of_capital","security":"S1","record_date":"2025-03-31","per_unit":"10","currency":"USD","payment_date":"2025-04-15"}` + "\n"
	in := t1135Journal("false", openingCash("A1", "500", "650"), openingCash("A2", "500", "650"), buyIn("A1"), buyIn("A2"), roc)
	sum, err := Summarize(load(t, in), dt(t, "2025-12-31"), rates, "T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	// Before the ROC the abroad amount is $650 throughout: first A2's US$500
	// of cash, then (once spent) A2's 50 of 100 units of S1 costing $1,300.
	// The ROC, US$10 a unit, pays US$1,000 worth $1,400: it wipes out S1's
	// ACB and puts US$500 in each account. A2's half of the cash pool's
	// $1,400 cost is $700, the new maximum. Sending all of it to one account
	// would give $0 or $1,400 instead.
	if f := sum.T1135; f == nil || f.MaxCostAmount.String() != "700" || f.FirstReached != dt(t, "2025-03-31") {
		t.Errorf("t1135 %+v (refused %+v); want 700 from the 2025-03-31 record date", f, sum.T1135Refused)
	}
}

// Decision 0038 point 3: an account drawn below what it holds leaves the
// per-account sums wrong for good, so a T1135 block for that year or any
// later year is refused when location matters (a security not attested as
// foreign property, or foreign cash). Attested foreign property counts
// wherever it is held, so it is exempt.
func TestT1135AccountOverdrawn(t *testing.T) {
	payFromA2 := func(date string) string {
		return `{"kind":"foreign_cash_payment","account":"A2","date":"` + date + `","currency":"USD","amount":"500"}` + "\n"
	}
	sellFromA2 := `{"kind":"sell","account":"A2","security":"S1","trade_date":"2025-06-02","settlement_date":"2025-06-02","quantity":"10","proceeds":"2000","commission":"0","currency":"CAD"}` + "\n"
	for _, c := range []struct {
		name, in string
		year     int
		refused  bool
	}{
		{"cash paid from an account that holds none", t1135Journal("false", openingCash("A1", "1000", "1300"), payFromA2("2025-06-02")), 2025, true},
		{"the same overdraw, a later year", t1135Journal("false", openingCash("A1", "1000", "1300"), payFromA2("2025-06-02")), 2026, true},
		{"overdraw after the year", t1135Journal("false", openingCash("A1", "1000", "1300"), payFromA2("2026-06-02")), 2025, false},
		{"shares not foreign property, sold from the wrong account", t1135Journal("false", openingShares("A1", "1000"), sellFromA2), 2025, true},
		{"attested foreign property sold from the wrong account", t1135Journal("true", openingShares("A1", "1000"), sellFromA2), 2025, false},
	} {
		sum, err := Summarize(load(t, c.in), dt(t, "2026-12-31"), usdRates(t, "2025-06-02=1.30", "2026-06-02=1.35"), "T1", c.year)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		got := sum.T1135Refused != nil && sum.T1135Refused.Code == cite.ErrAccountOverdrawn
		if got != c.refused {
			t.Errorf("%s (%d): t1135 %+v, refused %+v; want overdrawn refusal %v", c.name, c.year, sum.T1135, sum.T1135Refused, c.refused)
		}
		if got && !strings.Contains(sum.T1135Refused.Message, "account A2") {
			t.Errorf("%s: message %q should name account A2", c.name, sum.T1135Refused.Message)
		}
	}
}

// After an overdraw, an account can keep units or cash the pool no longer
// has. If the pool is then emptied, its holdings share must not divide by
// the empty pool: the ledger still computes, and the T1135 block is refused
// for the overdraw (PR #5 review, finding 2).
func TestT1135OverdrawThenEmptyPool(t *testing.T) {
	payFromA1 := `{"kind":"foreign_cash_payment","account":"A1","date":"2025-03-03","currency":"USD","amount":"800"}` + "\n"
	convertFromA2 := `{"kind":"fx_conversion","account":"A2","date":"2025-04-01","from_currency":"USD","from_amount":"200","to_currency":"CAD","to_amount":"270"}` + "\n"
	sellAllFromA1 := `{"kind":"sell","account":"A1","security":"S1","trade_date":"2025-06-02","settlement_date":"2025-06-02","quantity":"200","proceeds":"5000","commission":"0","currency":"CAD"}` + "\n"
	for name, in := range map[string]string{
		"cash":   t1135Journal("false", openingCash("A1", "500", "650"), openingCash("A2", "500", "650"), payFromA1, convertFromA2),
		"shares": t1135Journal("false", openingShares("A1", "1000"), openingShares("A2", "1000"), sellAllFromA1),
	} {
		entries := load(t, in)
		if _, err := Compute(entries, dt(t, "2025-12-31"), usdRates(t, "2025-03-03=1.30")); err != nil {
			t.Errorf("%s: ledger: %v", name, err)
			continue
		}
		sum, err := Summarize(entries, dt(t, "2025-12-31"), usdRates(t, "2025-03-03=1.30"), "T1", 2025)
		if err != nil {
			t.Errorf("%s: summary: %v", name, err)
			continue
		}
		if sum.T1135Refused == nil || sum.T1135Refused.Code != cite.ErrAccountOverdrawn {
			t.Errorf("%s: t1135 %+v, refused %+v; want %s", name, sum.T1135, sum.T1135Refused, cite.ErrAccountOverdrawn)
		}
	}
}
