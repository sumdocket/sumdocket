package engine

import (
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/ledger"
)

// spinOff is a journal where T1 holds 100 S1 at $1,000 and S1 spins off
// one S2 per share; currency and FMVs are the caller's.
func spinOff(currency, original, spun string, elect bool) string {
	in := defs + newSecurities + trade("buy", "2025-02-03", "100", "1000") +
		`{"kind":"spin_off","security":"S1","date":"2025-07-01","currency":"` + currency +
		`","receive":{"security":"S2","units_per_old":"1","fmv_per_unit":"` + spun + `"},"original_fmv_per_unit":"` + original +
		`","attest":"Form 8937; issuer's 86.1 information filing"}` + "\n"
	if elect {
		in += `{"kind":"spin_off_election","taxpayer":"T1","spin_off":10,"year":2025,"attest":"86.1 letter filed with the 2025 return"}` + "\n"
	}
	return in
}

// 05-ex 10: old ACB $1,000; FMVs immediately after: parent $800, spun $200;
// with the taxpayer's election the ACB splits $800 / $200 and there is no
// income (86.1(1), (3)). FMVs are ratios, so foreign ones need no rate.
func TestSpinOffElected(t *testing.T) {
	for _, currency := range []string{"CAD", "USD"} {
		res := computeOK(t, spinOff(currency, "8", "2", true))
		orig, spun := poolOf(t, res, "T1", "S1"), poolOf(t, res, "T1", "S2")
		wantPool(t, orig, "100", "800")
		wantPool(t, spun, "100", "200")
		wantReasons(t, lastRow(orig), cite.ClassCapital, cite.SpinOffElected)
		wantReasons(t, lastRow(spun), cite.ClassCapital, cite.SpinOffElected, cite.PoolAdd)
		if r := lastRow(orig); r.Note != "Form 8937; issuer's 86.1 information filing; election: 86.1 letter filed with the 2025 return" {
			t.Errorf("%s: original row note = %q", currency, r.Note)
		}
		if lastRow(orig).Disposition != nil || lastRow(orig).ACBDelta.Exact() != "-200" {
			t.Errorf("%s: original row = %+v", currency, lastRow(orig))
		}
	}
}

// Without the election 52(2) applies: the spin-off shares cost their FMV,
// the original ACB is unchanged, and the year summary lists a dividend in
// kind for the user to report as income.
func TestSpinOffNotElected(t *testing.T) {
	in := spinOff("USD", "8", "2", false)
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-07-01=1.5"))
	if err != nil {
		t.Fatal(err)
	}
	wantPool(t, poolOf(t, res, "T1", "S1"), "100", "1000")
	spun := poolOf(t, res, "T1", "S2")
	wantPool(t, spun, "100", "300")
	if r := lastRow(spun); r.FX == nil || r.Reasons[1] != cite.SpinOffNotElected {
		t.Errorf("spun row = %+v", r)
	}
	sum, err := Summarize(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-07-01=1.5"), "T1", 2025)
	if err != nil {
		t.Fatal(err)
	}
	want := []ledger.DividendInKind{{Seq: 10, Date: dt(t, "2025-07-01"), Security: "S2", Amount: spun.ACB}}
	if len(sum.DividendsInKind) != 1 || sum.DividendsInKind[0].Seq != want[0].Seq || sum.DividendsInKind[0].Amount.Exact() != "300" ||
		sum.DividendsInKind[0].Security != "S2" || len(sum.DividendsInKind[0].Reasons) == 0 {
		t.Errorf("dividends in kind = %+v", sum.DividendsInKind)
	}
	if !sum.NetGainOrLoss.IsZero() {
		t.Errorf("the dividend must stay out of the capital totals: net = %s", sum.NetGainOrLoss)
	}
}

// Each taxpayer's election is their own; units move account by account.
func TestSpinOffPerTaxpayerAndAccount(t *testing.T) {
	in := spinOff("CAD", "8", "2", true) + `{"kind":"define_taxpayer","id":"T2"}
{"kind":"define_account","id":"B1","taxpayer":"T2","type":"taxable"}
`
	// T2 buys before the spin-off date, entered later in the journal.
	in += `{"kind":"buy","account":"B1","security":"S1","trade_date":"2025-03-01","settlement_date":"2025-03-01","quantity":"10","cost":"50","commission":"0","currency":"CAD"}` + "\n"
	s, res, err := compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	wantPool(t, poolOf(t, res, "T2", "S1"), "10", "50") // no election: unchanged
	wantPool(t, poolOf(t, res, "T2", "S2"), "10", "20") // FMV cost
	wantPool(t, poolOf(t, res, "T1", "S2"), "100", "200")
	if got := s.held.units[accountKey{"T2", "B1", "S2"}]; got.Exact() != "10" {
		t.Errorf("S2 held in B1 = %s", got)
	}
}

func TestSpinOffRefusals(t *testing.T) {
	computeErr(t, "nobody holds the original", defs+newSecurities+
		`{"kind":"spin_off","security":"S1","date":"2025-07-01","currency":"CAD","receive":{"security":"S2","units_per_old":"1","fmv_per_unit":"2"},"original_fmv_per_unit":"8","attest":"x"}
`, cite.ErrSpinOffNoHolding)
}

// Received spin-off shares are acquisitions for rule 4.
func TestSpinOffSharesAreAcquisitions(t *testing.T) {
	in := defs + newSecurities + trade("buy", "2025-02-03", "100", "1000") +
		`{"kind":"buy","account":"A1","security":"S2","trade_date":"2025-02-03","settlement_date":"2025-02-03","quantity":"100","cost":"500","commission":"0","currency":"CAD"}
{"kind":"sell","account":"A1","security":"S2","trade_date":"2025-06-20","settlement_date":"2025-06-20","quantity":"100","proceeds":"100","commission":"0","currency":"CAD"}
{"kind":"registered_repurchase_declaration","sale":11,"quantity":"0"}
{"kind":"spin_off","security":"S1","date":"2025-07-01","currency":"CAD","receive":{"security":"S2","units_per_old":"1","fmv_per_unit":"2"},"original_fmv_per_unit":"8","attest":"x"}
`
	res := computeOK(t, in)
	if d := poolOf(t, res, "T1", "S2").Rows[1].Disposition; d.Denied.Exact() != "400" {
		t.Errorf("denied = %s, want 400", d.Denied)
	}
}
