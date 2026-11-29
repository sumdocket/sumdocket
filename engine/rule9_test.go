package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/ledger"
)

// newSecurities defines S2 and S3, classified capital (seq 5-8 after defs).
const newSecurities = `{"kind":"define_security","id":"S2","issuer":"Y","class":"common","currency":"CAD"}
{"kind":"classify","security":"S2","classification":"capital"}
{"kind":"define_security","id":"S3","issuer":"Y","class":"preferred","currency":"CAD"}
{"kind":"classify","security":"S3","classification":"capital"}
`

func reorgLine(route, receive string) string {
	return `{"kind":"reorganization","route":"` + route + `","security":"S1","date":"2025-06-02","currency":"CAD","receive":` +
		receive + `,"attest":"circular"}` + "\n"
}

func poolOf(t *testing.T, res *ledger.Result, tp event.TaxpayerID, sec event.SecurityID) ledger.Pool {
	t.Helper()
	for _, p := range res.Pools {
		if p.Taxpayer == tp && p.Security == sec {
			return p
		}
	}
	t.Fatalf("no pool %s/%s", tp, sec)
	return ledger.Pool{}
}

func lastRow(p ledger.Pool) ledger.Row { return p.Rows[len(p.Rows)-1] }

func wantPool(t *testing.T, p ledger.Pool, units, acb string) {
	t.Helper()
	if p.Units.Exact() != units || p.ACB.Exact() != acb {
		t.Errorf("pool %s/%s = %s / %s, want %s / %s", p.Taxpayer, p.Security, p.Units, p.ACB, units, acb)
	}
}

func wantReasons(t *testing.T, row ledger.Row, want ...cite.Code) {
	t.Helper()
	if len(row.Reasons) != len(want) {
		t.Errorf("seq %d reasons = %v, want %v", row.Seq, row.Reasons, want)
		return
	}
	for i := range want {
		if row.Reasons[i] != want[i] {
			t.Errorf("seq %d reasons = %v, want %v", row.Seq, row.Reasons, want)
			return
		}
	}
}

func computeOK(t *testing.T, in string) *ledger.Result {
	t.Helper()
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func computeErr(t *testing.T, name, in string, code cite.ErrorCode) {
	t.Helper()
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if !cite.IsCode(err, code) || res != nil {
		t.Errorf("%s: res = %v, err = %v; want nil, %s", name, res, err, code)
	}
}

// 05-ex 9A: a $1,000 ACB convertible holding exchanged solely for 50
// shares carries $1,000 into them; 51(1)(c): not a disposition.
func TestRoute51Conversion(t *testing.T) {
	in := defs + newSecurities + trade("buy", "2025-02-03", "100", "1000") +
		reorgLine("51", `[{"security":"S2","units_per_old":"0.5"}]`)
	res := computeOK(t, in)
	old, got := poolOf(t, res, "T1", "S1"), poolOf(t, res, "T1", "S2")
	wantPool(t, old, "0", "0")
	wantPool(t, got, "50", "1000")
	r := lastRow(old)
	if r.Disposition != nil || r.UnitsOut.Exact() != "100" || r.ACBDelta.Exact() != "-1000" || r.Note != "circular" {
		t.Errorf("old row = %+v", r)
	}
	wantReasons(t, r, cite.ClassCapital, cite.RolloverConversion)
	wantReasons(t, lastRow(got), cite.ClassCapital, cite.RolloverConversion, cite.PoolAdd)
}

// 05-ex 9B: $1,000 ACB exchanged for shares worth $1,600: the deemed
// disposition at ACB is reported with no gain; the new ACB is $1,000.
func TestRoute851ShareExchange(t *testing.T) {
	for _, route := range []string{"85.1", "85.1(5)"} {
		in := defs + newSecurities + trade("buy", "2025-02-03", "100", "1000") +
			reorgLine(route, `[{"security":"S2","units_per_old":"2","fmv_per_unit":"8"}]`)
		res := computeOK(t, in)
		wantPool(t, poolOf(t, res, "T1", "S2"), "200", "1000")
		d := lastRow(poolOf(t, res, "T1", "S1")).Disposition
		if d == nil || d.Proceeds.Exact() != "1000" || d.ACBAllocated.Exact() != "1000" || !d.GainLoss.IsZero() || !d.Allowed.IsZero() {
			t.Errorf("%s: disposition = %+v", route, d)
		}
		wantReasons(t, lastRow(poolOf(t, res, "T1", "S1")), cite.ClassCapital, cite.RolloverShareExchange)
	}
}

// 05-ex 9D: old ACB $1,200; new classes worth 3:1 give $900 / $300, by
// FMV or by the issuer's percentages.
func TestRoute87Amalgamation(t *testing.T) {
	for name, receive := range map[string]string{
		"fmv":     `[{"security":"S2","units_per_old":"1","fmv_per_unit":"30"},{"security":"S3","units_per_old":"0.5","fmv_per_unit":"20"}]`,
		"percent": `[{"security":"S2","units_per_old":"1","allocation_percent":"75"},{"security":"S3","units_per_old":"0.5","allocation_percent":"25"}]`,
	} {
		in := defs + newSecurities + trade("buy", "2025-02-03", "100", "1200") + reorgLine("87", receive)
		res := computeOK(t, in)
		wantPool(t, poolOf(t, res, "T1", "S2"), "100", "900")
		wantPool(t, poolOf(t, res, "T1", "S3"), "50", "300")
		wantReasons(t, lastRow(poolOf(t, res, "T1", "S1")), cite.ClassCapital, cite.RolloverAmalgamation, cite.RolloverFMVAllocation)
		wantReasons(t, lastRow(poolOf(t, res, "T1", "S3")), cite.ClassCapital, cite.RolloverAmalgamation, cite.RolloverFMVAllocation, cite.PoolAdd)
		if d := lastRow(poolOf(t, res, "T1", "S1")).Disposition; d == nil || d.Proceeds.Exact() != "1200" {
			t.Errorf("%s: disposition = %+v", name, d)
		}
	}
}

// Every holder is rolled over; units move account by account (T1135,
// decision 0038), and an existing pool of the new security averages in.
func TestReorganizationEveryHolderAndAccount(t *testing.T) {
	in := defs + newSecurities + `{"kind":"define_account","id":"A2","taxpayer":"T1","type":"taxable"}
{"kind":"define_taxpayer","id":"T2"}
{"kind":"define_account","id":"B1","taxpayer":"T2","type":"taxable"}
` + trade("buy", "2025-02-03", "100", "1000") +
		`{"kind":"buy","account":"A2","security":"S1","trade_date":"2025-02-04","settlement_date":"2025-02-04","quantity":"50","cost":"800","commission":"0","currency":"CAD"}
{"kind":"buy","account":"B1","security":"S1","trade_date":"2025-02-04","settlement_date":"2025-02-04","quantity":"10","cost":"90","commission":"0","currency":"CAD"}
{"kind":"buy","account":"B1","security":"S2","trade_date":"2025-02-05","settlement_date":"2025-02-05","quantity":"5","cost":"100","commission":"0","currency":"CAD"}
` + reorgLine("85.1", `[{"security":"S2","units_per_old":"1.5"}]`)
	s, res, err := compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	wantPool(t, poolOf(t, res, "T1", "S2"), "225", "1800")
	wantPool(t, poolOf(t, res, "T2", "S2"), "20", "190")
	for k, want := range map[accountKey]string{
		{"T1", "A1", "S2"}: "150", {"T1", "A2", "S2"}: "75", {"T2", "B1", "S2"}: "20",
		{"T1", "A1", "S1"}: "0", {"T2", "B1", "S1"}: "0",
	} {
		if got := s.held.units[k]; got.Exact() != want {
			t.Errorf("held %v = %s, want %s", k, got, want)
		}
	}
}

func TestReorganizationRefusals(t *testing.T) {
	held := defs + newSecurities + trade("buy", "2025-02-03", "100", "1000")
	computeErr(t, "nobody holds the old security", defs+newSecurities+reorgLine("85.1", `[{"security":"S2","units_per_old":"1"}]`), cite.ErrReorgNoHolding)
	computeErr(t, "received classified differently", held+`{"kind":"define_security","id":"S9","issuer":"Z","class":"common","currency":"CAD"}
{"kind":"classify","security":"S9","classification":"business"}
`+reorgLine("85.1", `[{"security":"S9","units_per_old":"1"}]`), cite.ErrReorgClassification)
	computeErr(t, "received unclassified", held+`{"kind":"define_security","id":"S9","issuer":"Z","class":"common","currency":"CAD"}
`+reorgLine("85.1", `[{"security":"S9","units_per_old":"1"}]`), cite.ErrMissingClassification)
	computeErr(t, "classification conflict on the received security", held+`{"kind":"classify","security":"S2","classification":"business"}
`+reorgLine("85.1", `[{"security":"S2","units_per_old":"1"}]`), cite.ErrClassificationChange)
}

// A business-classified security is converted outside the capital ledger.
func TestReorganizationOfBusinessSecurity(t *testing.T) {
	in := `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"business"}
{"kind":"define_security","id":"S2","issuer":"Y","class":"common","currency":"CAD"}
{"kind":"classify","security":"S2","classification":"business"}
` + trade("buy", "2025-02-03", "100", "1000") + reorgLine("85.1", `[{"security":"S2","units_per_old":"1"}]`) +
		`{"kind":"sell","account":"A1","security":"S2","trade_date":"2025-07-02","settlement_date":"2025-07-02","quantity":"100","proceeds":"1500","commission":"0","currency":"CAD"}
`
	res := computeOK(t, in)
	if len(res.Pools) != 0 || len(res.Excluded) != 3 || res.Excluded[1].Event != string(event.KindReorganization) {
		t.Errorf("pools = %v, excluded = %+v", res.Pools, res.Excluded)
	}
}

// Rule 4 tests the substituted property at the window's end (05 rule 4),
// which the engine does not model: a reacquisition of the sold security
// converted inside the window is refused. Without a reacquisition the
// window denies nothing and the exchange is fine.
func TestReorganizationInsideSuperficialLossWindow(t *testing.T) {
	base := defs + newSecurities + trade("buy", "2025-02-03", "100", "1000") +
		trade("sell", "2025-05-20", "100", "600") +
		`{"kind":"registered_repurchase_declaration","sale":10,"quantity":"0"}
`
	rebuy := trade("buy", "2025-05-25", "100", "650")
	computeErr(t, "reacquired then converted", base+rebuy+reorgLine("85.1", `[{"security":"S2","units_per_old":"1"}]`), cite.ErrSubstitutedProperty)

	kept := defs + newSecurities + trade("buy", "2025-02-03", "200", "2000") + trade("sell", "2025-05-20", "100", "600") +
		`{"kind":"registered_repurchase_declaration","sale":10,"quantity":"0"}
` + reorgLine("85.1", `[{"security":"S2","units_per_old":"1"}]`)
	res := computeOK(t, kept) // nothing reacquired: the loss stands
	if d := poolOf(t, res, "T1", "S1").Rows[1].Disposition; !d.Denied.IsZero() || d.Allowed.Exact() != "-400" {
		t.Errorf("no reacquisition: disposition = %+v", d)
	}
	in := base + rebuy + `{"kind":"reorganization","route":"85.1","security":"S1","date":"2025-06-25","currency":"CAD","receive":[{"security":"S2","units_per_old":"1"}],"attest":"circular"}
`
	res = computeOK(t, in) // day 36: after the window
	if d := poolOf(t, res, "T1", "S1").Rows[1].Disposition; d.Denied.Exact() != "400" {
		t.Errorf("denied = %s, want 400", d.Denied)
	}
}

// Shares received are acquisitions for rule 4 (decision 0046 point 9): a
// loss sale of S2 followed by receiving S2 in the window is superficial.
func TestReceivedSharesAreAcquisitions(t *testing.T) {
	in := defs + newSecurities + trade("buy", "2025-02-03", "10", "100") +
		`{"kind":"buy","account":"A1","security":"S2","trade_date":"2025-02-03","settlement_date":"2025-02-03","quantity":"10","cost":"500","commission":"0","currency":"CAD"}
{"kind":"sell","account":"A1","security":"S2","trade_date":"2025-05-25","settlement_date":"2025-05-25","quantity":"10","proceeds":"300","commission":"0","currency":"CAD"}
{"kind":"registered_repurchase_declaration","sale":11,"quantity":"0"}
` + reorgLine("85.1", `[{"security":"S2","units_per_old":"1"}]`)
	res := computeOK(t, in)
	s2 := poolOf(t, res, "T1", "S2")
	if d := s2.Rows[1].Disposition; d.Denied.Exact() != "200" {
		t.Errorf("denied = %s, want 200", d.Denied)
	}
	wantPool(t, s2, "10", "300") // $100 rolled over plus the $200 denied loss
}

func boot86(acb, receive, boot string) string {
	return defs + newSecurities + trade("buy", "2025-02-03", "100", acb) +
		`{"kind":"reorganization","route":"86","security":"S1","date":"2025-06-02","currency":"CAD","receive":` + receive +
		`,"boot_per_old":"` + boot + `","attest":"circular"}` + "\n"
}

// 05-ex 9C and ITA 86(1): the boot is taken off the ACB first; the new
// shares cost what remains (never below zero); proceeds are their cost
// plus the boot, so a gain arises only when the boot exceeds the ACB.
func TestRoute86Reorganization(t *testing.T) {
	cases := []struct {
		name, acb, receive, boot string
		costs                    map[event.SecurityID]string
		proceeds, gain           string
	}{
		{"05-ex 9C", "1000", `[{"security":"S2","units_per_old":"1"}]`, "2", map[event.SecurityID]string{"S2": "800"}, "1000", "0"},
		{"boot above ACB", "150", `[{"security":"S2","units_per_old":"1"}]`, "2", map[event.SecurityID]string{"S2": "0"}, "200", "50"},
		{"two classes", "1000", `[{"security":"S2","units_per_old":"1","fmv_per_unit":"6"},{"security":"S3","units_per_old":"1","fmv_per_unit":"2"}]`, "2",
			map[event.SecurityID]string{"S2": "600", "S3": "200"}, "1000", "0"},
	}
	for _, c := range cases {
		res := computeOK(t, boot86(c.acb, c.receive, c.boot))
		for sec, cost := range c.costs {
			wantPool(t, poolOf(t, res, "T1", sec), "100", cost)
		}
		old := lastRow(poolOf(t, res, "T1", "S1"))
		d := old.Disposition
		if d == nil || d.Proceeds.Exact() != c.proceeds || d.ACBAllocated.Exact() != c.acb || d.GainLoss.Exact() != c.gain || d.Allowed.Exact() != c.gain {
			t.Errorf("%s: disposition = %+v", c.name, d)
		}
		if old.Reasons[1] != cite.RolloverReorganization {
			t.Errorf("%s: reasons = %v", c.name, old.Reasons)
		}
	}
}

// Foreign boot is translated on the effective date and acquires foreign
// cash; FMVs are only ratios and need no rate.
func TestRoute86ForeignBoot(t *testing.T) {
	in := defs + newSecurities + trade("buy", "2025-02-03", "100", "1000") +
		`{"kind":"reorganization","route":"86","security":"S1","date":"2025-06-02","currency":"USD","receive":[{"security":"S2","units_per_old":"1","fmv_per_unit":"6"},{"security":"S3","units_per_old":"1","fmv_per_unit":"2"}],"boot_per_old":"1","attest":"circular"}
`
	s, res, err := compute(load(t, in), dt(t, "2025-12-31"), usdRates(t, "2025-06-02=1.4"))
	if err != nil {
		t.Fatal(err)
	}
	wantPool(t, poolOf(t, res, "T1", "S2"), "100", "645") // (1000 - 140) x 3/4
	wantPool(t, poolOf(t, res, "T1", "S3"), "100", "215")
	old := lastRow(poolOf(t, res, "T1", "S1"))
	if old.FX == nil || old.Disposition.Proceeds.Exact() != "1000" || !slices.Contains(old.Reasons, cite.FXTranslated) {
		t.Errorf("old row = %+v", old)
	}
	cash := cashPool(t, res, "USD")
	if cash.Units.Exact() != "100" || cash.ACB.Exact() != "140" {
		t.Errorf("USD cash = %s / %s, want 100 / 140", cash.Units, cash.ACB)
	}
	if got := s.held.cash[cashAccountKey{"T1", "A1", "USD"}]; got.Exact() != "100" {
		t.Errorf("USD held in A1 = %s, want 100", got)
	}
}

// transfer85 is a journal where T1 holds 100 S1 at acb and transfers them
// under 85(1).
func transfer85(acb, fmv, elected, boot, receive string) string {
	b := ""
	if boot != "" {
		b = `,"boot":"` + boot + `"`
	}
	return defs + newSecurities + trade("buy", "2025-02-03", "100", acb) +
		`{"kind":"elected_transfer","account":"A1","security":"S1","date":"2025-06-02","units":"100","currency":"CAD","fmv":"` + fmv +
		`","elected_amount":"` + elected + `","receive":` + receive + b + `,"attest":"T2057 filed 2025-09-30"}` + "\n"
}

const common85 = `[{"security":"S2","units":"100","fmv":"1600","type":"common"}]`

// ITA 85(1): the elected amount within its floors and ceiling, and the
// costs of the consideration under (f)-(h).
func TestRoute85ElectedTransfer(t *testing.T) {
	cases := []struct {
		name, acb, fmv, elected, boot, receive string
		proceeds, gain                         string
		adjusted                               bool
		costs                                  map[event.SecurityID]string
	}{
		{"05-ex 9E", "1000", "1600", "1000", "", common85, "1000", "0", false, map[event.SecurityID]string{"S2": "1000"}},
		{"(b) boot floor", "400", "1600", "500", "700", `[{"security":"S2","units":"100","fmv":"900","type":"common"}]`, "700", "300", true,
			map[event.SecurityID]string{"S2": "0"}},
		{"(c) ceiling", "1000", "1600", "2000", "", common85, "1600", "600", true, map[event.SecurityID]string{"S2": "1600"}},
		{"(g)-(h) preferred then common", "1000", "1600", "1000", "",
			`[{"security":"S3","units":"60","fmv":"600","type":"preferred"},{"security":"S2","units":"100","fmv":"1000","type":"common"}]`,
			"1000", "0", false, map[event.SecurityID]string{"S3": "600", "S2": "400"}},
		{"(g) preferred capped at FMV", "1000", "1600", "1000", "",
			`[{"security":"S3","units":"60","fmv":"300","type":"preferred"},{"security":"S2","units":"100","fmv":"1300","type":"common"}]`,
			"1000", "0", false, map[event.SecurityID]string{"S3": "300", "S2": "700"}},
		{"(e.3) greater of (c.1) and (b)", "500", "1600", "400", "700", `[{"security":"S2","units":"100","fmv":"900","type":"common"}]`, "700", "200", true,
			map[event.SecurityID]string{"S2": "0"}},
		{"(b) subject to (c)", "1000", "1600", "1000", "2000", `[{"security":"S2","units":"100","fmv":"1","type":"common"}]`, "1600", "600", true,
			map[event.SecurityID]string{"S2": "0"}},
		{"(c.1) floor at cost amount", "1000", "1600", "300", "", common85, "1000", "0", true, map[event.SecurityID]string{"S2": "1000"}},
	}
	for _, c := range cases {
		res := computeOK(t, transfer85(c.acb, c.fmv, c.elected, c.boot, c.receive))
		for sec, cost := range c.costs {
			if p := poolOf(t, res, "T1", sec); p.ACB.Exact() != cost {
				t.Errorf("%s: %s cost = %s, want %s", c.name, sec, p.ACB, cost)
			}
		}
		old := lastRow(poolOf(t, res, "T1", "S1"))
		d := old.Disposition
		if d == nil || d.Proceeds.Exact() != c.proceeds || d.ACBAllocated.Exact() != c.acb || d.GainLoss.Exact() != c.gain {
			t.Errorf("%s: disposition = %+v", c.name, d)
		}
		if got := slices.Contains(old.Reasons, cite.ElectedAmountAdjusted); got != c.adjusted {
			t.Errorf("%s: reasons = %v, want adjusted %v", c.name, old.Reasons, c.adjusted)
		}
		if old.Reasons[1] != cite.ElectedTransfer {
			t.Errorf("%s: reasons = %v", c.name, old.Reasons)
		}
	}
}

// Part of a pool can be transferred: the cost amount is the pool's average
// ACB of the units transferred, and units move out of the one account.
func TestRoute85PartialTransfer(t *testing.T) {
	in := defs + newSecurities + trade("buy", "2025-02-03", "200", "2000") +
		`{"kind":"elected_transfer","account":"A1","security":"S1","date":"2025-06-02","units":"50","currency":"CAD","fmv":"800","elected_amount":"500","receive":[{"security":"S2","units":"10","fmv":"800","type":"common"}],"attest":"T2057"}
`
	s, res, err := compute(load(t, in), dt(t, "2025-12-31"), nil)
	if err != nil {
		t.Fatal(err)
	}
	wantPool(t, poolOf(t, res, "T1", "S1"), "150", "1500")
	wantPool(t, poolOf(t, res, "T1", "S2"), "10", "500")
	if got := s.held.units[accountKey{"T1", "A1", "S2"}]; got.Exact() != "10" {
		t.Errorf("S2 held in A1 = %s", got)
	}
}

func TestRoute85Refusals(t *testing.T) {
	// Q11 amendment: FMV below ACB makes (c.1) pin the elected amount at FMV,
	// a loss the engine cannot test under 40(2)(g).
	computeErr(t, "loss-producing election", transfer85("1000", "800", "800", "", common85), cite.ErrLossElection)
	computeErr(t, "more units than held", defs+newSecurities+trade("buy", "2025-02-03", "10", "100")+
		`{"kind":"elected_transfer","account":"A1","security":"S1","date":"2025-06-02","units":"100","currency":"CAD","fmv":"1","elected_amount":"1","receive":`+common85+`,"attest":"x"}
`, cite.ErrInsufficientUnits)
}

func taxable(fmv, boot, extra string) string {
	b := ""
	if boot != "" {
		b = `,"boot_per_old":"` + boot + `"`
	}
	return defs + newSecurities + trade("buy", "2025-02-03", "100", "1000") +
		`{"kind":"reorganization","route":"taxable","security":"S1","date":"2025-06-02","currency":"CAD","receive":[{"security":"S2","units_per_old":"1","fmv_per_unit":"` +
		fmv + `"}]` + b + `,"attest":"Arrangement circular: a taxable exchange"}` + "\n" + extra
}

// A taxable exchange is a disposition at the FMV of everything received,
// which then costs its FMV (05 rule 2; ITA 40(1)).
func TestTaxableExchange(t *testing.T) {
	res := computeOK(t, taxable("12", "2", ""))
	wantPool(t, poolOf(t, res, "T1", "S2"), "100", "1200")
	old := lastRow(poolOf(t, res, "T1", "S1"))
	if d := old.Disposition; d.Proceeds.Exact() != "1400" || d.GainLoss.Exact() != "400" || d.Allowed.Exact() != "400" {
		t.Errorf("disposition = %+v", d)
	}
	wantReasons(t, old, cite.ClassCapital, cite.ExchangeTaxable)

	// Foreign FMVs are translated on the effective date.
	usd := strings.Replace(taxable("10", "", ""), `"route":"taxable","security":"S1","date":"2025-06-02","currency":"CAD"`,
		`"route":"taxable","security":"S1","date":"2025-06-02","currency":"USD"`, 1)
	res, err := Compute(load(t, usd), dt(t, "2025-12-31"), usdRates(t, "2025-06-02=1.5"))
	if err != nil {
		t.Fatal(err)
	}
	wantPool(t, poolOf(t, res, "T1", "S2"), "100", "1500")
	if d := lastRow(poolOf(t, res, "T1", "S1")).Disposition; d.GainLoss.Exact() != "500" {
		t.Errorf("USD: disposition = %+v", d)
	}
}

// A loss on a taxable exchange goes through rule 4 like a sale's.
func TestTaxableExchangeLoss(t *testing.T) {
	decl := `{"kind":"registered_repurchase_declaration","sale":10,"quantity":"0"}` + "\n"
	res := computeOK(t, taxable("6", "", decl))
	if d := lastRow(poolOf(t, res, "T1", "S1")).Disposition; d.GainLoss.Exact() != "-400" || d.Allowed.Exact() != "-400" {
		t.Errorf("disposition = %+v", d)
	}
	computeErr(t, "no declaration", taxable("6", "", ""), cite.ErrDeclarationMissing)

	// A reacquisition in the window: rule 4 would test the substituted
	// property, which is not traced.
	rebought := strings.Replace(taxable("6", "", ""), trade("buy", "2025-02-03", "100", "1000"),
		trade("buy", "2025-02-03", "100", "1000")+trade("buy", "2025-05-20", "1", "7"), 1)
	rebought += `{"kind":"registered_repurchase_declaration","sale":11,"quantity":"0"}` + "\n"
	computeErr(t, "reacquired in the window", rebought, cite.ErrSubstitutedProperty)
}

// Two taxpayers with a loss on one exchange share its one declaration. A
// registered repurchase is replaced by the exchange too, which is the
// substituted-property case; and spouses' windows would overlap (decision
// 0047 point 4).
func TestTaxableExchangeLossesOfSeveralTaxpayers(t *testing.T) {
	two := func(spouse, quantity string) string {
		return defs + newSecurities + `{"kind":"define_taxpayer","id":"T2"` + spouse + `}
{"kind":"define_account","id":"B1","taxpayer":"T2","type":"taxable"}
` + trade("buy", "2025-02-03", "100", "1000") +
			`{"kind":"buy","account":"B1","security":"S1","trade_date":"2025-02-03","settlement_date":"2025-02-03","quantity":"10","cost":"100","commission":"0","currency":"CAD"}
{"kind":"reorganization","route":"taxable","security":"S1","date":"2025-06-02","currency":"CAD","receive":[{"security":"S2","units_per_old":"1","fmv_per_unit":"6"}],"attest":"x"}
{"kind":"registered_repurchase_declaration","sale":13,"quantity":"` + quantity + `"}
`
	}
	computeOK(t, two("", "0"))
	computeErr(t, "a registered repurchase", two("", "5"), cite.ErrSubstitutedProperty)
	computeErr(t, "spouses", two(`,"spouse_of":"T1"`, "0"), cite.ErrOverlappingWindows)
}

// A taxpayer who elects out of 85.1 is taxed at FMV; others still roll
// over (decision 0047 point 2).
func TestElectionOut(t *testing.T) {
	in := defs + newSecurities + `{"kind":"define_taxpayer","id":"T2"}
{"kind":"define_account","id":"B1","taxpayer":"T2","type":"taxable"}
` + trade("buy", "2025-02-03", "100", "1000") +
		`{"kind":"buy","account":"B1","security":"S1","trade_date":"2025-02-03","settlement_date":"2025-02-03","quantity":"10","cost":"100","commission":"0","currency":"CAD"}
{"kind":"reorganization","route":"85.1","security":"S1","date":"2025-06-02","currency":"CAD","receive":[{"security":"S2","units_per_old":"1","fmv_per_unit":"16"}],"attest":"x"}
{"kind":"rollover_election_out","taxpayer":"T1","reorganization":13,"attest":"gain on the 2025 Schedule 3"}
`
	res := computeOK(t, in)
	wantPool(t, poolOf(t, res, "T1", "S2"), "100", "1600")
	wantPool(t, poolOf(t, res, "T2", "S2"), "10", "100")
	old := lastRow(poolOf(t, res, "T1", "S1"))
	if d := old.Disposition; d.Proceeds.Exact() != "1600" || d.GainLoss.Exact() != "600" {
		t.Errorf("disposition = %+v", d)
	}
	wantReasons(t, old, cite.ClassCapital, cite.ExchangeElectionOut)
	if old.Note != "x; election: gain on the 2025 Schedule 3" {
		t.Errorf("note = %q", old.Note)
	}

	noFMV := strings.Replace(in, `,"fmv_per_unit":"16"`, "", 1)
	computeErr(t, "election-out without FMV", noFMV, cite.ErrFMVRequired)
}
