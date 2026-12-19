package eventfile

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
)

func readFile(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestReadAllKinds(t *testing.T) {
	evs, err := ReadAll(bytes.NewReader(readFile(t, "all_kinds.jsonl")))
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 33 {
		t.Fatalf("got %d events, want 33", len(evs))
	}
	seen := map[event.Kind]bool{}
	for _, e := range evs {
		seen[e.Kind()] = true
	}
	for _, k := range event.Kinds() {
		if !seen[k] {
			t.Errorf("sample file lacks kind %s", k)
		}
	}
	if slip := evs[24].(event.T3Slip); slip.Box42.Exact() != "-1.5" || slip.Box21.Exact() != "40" || slip.Year != 2025 {
		t.Errorf("t3_slip decoded wrong: %+v", slip)
	}
	b := evs[5].(event.Buy)
	if b.Cost.Exact() != "1000" || b.Commission.Exact() != "10" || b.Quantity.Exact() != "100" ||
		b.TradeDate.String() != "2025-02-03" || b.Account != "A1" {
		t.Errorf("buy decoded wrong: %+v", b)
	}
	if evs[1].(event.DefineTaxpayer).SpouseOf != "T1" {
		t.Error("spouse_of not decoded")
	}
	if evs[8].(event.RegisteredRepurchaseDeclaration).Sale != 8 {
		t.Error("sale seq not decoded")
	}
	if roc := evs[10].(event.ReturnOfCapital); roc.PerUnit.Exact() != "-0.25" || roc.PaymentDate.String() != "2025-04-15" {
		t.Errorf("return of capital decoded wrong: %+v", roc)
	}
	if lb := evs[15].(event.OpeningLossBalance); lb.Year != 2023 {
		t.Errorf("year decoded wrong: %+v", lb)
	}
	if acct := evs[16].(event.DefineAccount); acct.Location != event.OutsideCanada {
		t.Errorf("location decoded wrong: %+v", acct)
	}
	if sec := evs[17].(event.DefineSecurity); sec.SpecifiedForeignProperty == nil || !*sec.SpecifiedForeignProperty || sec.Currency != "USD" {
		t.Errorf("specified_foreign_property decoded wrong: %+v", sec)
	}
	if evs[3].(event.DefineSecurity).SpecifiedForeignProperty != nil {
		t.Error("an omitted specified_foreign_property must stay unstated (nil), not false")
	}
	if re := evs[18].(event.ReinvestedDistribution); re.PaymentDate.String() != "2025-07-15" {
		t.Errorf("reinvestment payment_date decoded wrong: %+v", re)
	}
	if c := evs[19].(event.FXConversion); c.FromCurrency != "CAD" || c.FromAmount.Exact() != "1370" || c.ToAmount.Exact() != "1000" {
		t.Errorf("fx_conversion decoded wrong: %+v", c)
	}
	if r := evs[20].(event.ForeignCashReceipt); r.Note == "" || r.Amount.Exact() != "42.5" {
		t.Errorf("foreign_cash_receipt decoded wrong: %+v", r)
	}
	if tr := evs[22].(event.ForeignCashTransfer); tr.FromAccount != "A1" || tr.ToAccount != "A2" {
		t.Errorf("foreign_cash_transfer decoded wrong: %+v", tr)
	}
	if o := evs[23].(event.OpeningForeignCash); o.ACB.Exact() != "2650" || o.Attestation == "" {
		t.Errorf("opening_foreign_cash decoded wrong: %+v", o)
	}
	if r := evs[25].(event.Reorganization); r.Route != event.Route86 || len(r.Receive) != 2 ||
		r.Receive[1].UnitsPerOld.Exact() != "0.5" || r.Receive[1].FMVPerUnit.Exact() != "20" ||
		r.Receive[0].Percent != nil || r.BootPerOld.Exact() != "2" {
		t.Errorf("reorganization decoded wrong: %+v", r)
	}
	if r := evs[26].(event.Reorganization); r.Receive[0].Percent.Exact() != "62.5" || r.Receive[0].FMVPerUnit != nil || r.BootPerOld != nil {
		t.Errorf("reorganization with percentages decoded wrong: %+v", r)
	}
	if x := evs[27].(event.ElectedTransfer); x.ElectedAmount.Exact() != "1000" || x.FMV.Exact() != "1600" ||
		x.Receive[0].Type != event.ShareCommon || x.Receive[0].FMV.Exact() != "1300" || x.Boot.Exact() != "300" {
		t.Errorf("elected_transfer decoded wrong: %+v", x)
	}
	if so := evs[28].(event.SpinOff); so.Receive.Security != "S4" || so.OriginalFMVPerUnit.Exact() != "120" {
		t.Errorf("spin_off decoded wrong: %+v", so)
	}
	if el := evs[29].(event.SpinOffElection); el.SpinOff != 29 || el.Year != 2025 || el.Attest == "" {
		t.Errorf("spin_off_election decoded wrong: %+v", el)
	}
	if out := evs[30].(event.RolloverElectionOut); out.Reorganization != 26 || out.Attest == "" {
		t.Errorf("rollover_election_out decoded wrong: %+v", out)
	}
}

// Nested receive objects are as strict as the line itself.
func TestStrictNestedReceive(t *testing.T) {
	reorg := func(receive string) string {
		return `{"kind":"reorganization","route":"85.1","security":"S1","date":"2025-06-02","currency":"CAD","receive":` + receive + `,"attest":"x"}`
	}
	spin := func(receive string) string {
		return `{"kind":"spin_off","security":"S1","date":"2025-07-01","currency":"USD","receive":` + receive + `,"original_fmv_per_unit":"1","attest":"x"}`
	}
	cases := map[string]string{
		"receive not an array":    reorg(`{"security":"S2","units_per_old":"1"}`),
		"receive empty":           reorg(`[]`),
		"receive item not object": reorg(`["S2"]`),
		"receive unknown key":     reorg(`[{"security":"S2","units_per_old":"1","ratio":"1"}]`),
		"receive duplicate key":   reorg(`[{"security":"S2","security":"S3","units_per_old":"1"}]`),
		"receive missing units":   reorg(`[{"security":"S2"}]`),
		"receive null":            reorg(`null`),
		"receive number units":    reorg(`[{"security":"S2","units_per_old":1}]`),
		"receive too precise":     reorg(`[{"security":"S2","units_per_old":"0.123456789"}]`),
		"spin-off receive array":  spin(`[{"security":"S2","units_per_old":"1","fmv_per_unit":"1"}]`),
		"spin-off unknown key":    spin(`{"security":"S2","units_per_old":"1","fmv_per_unit":"1","type":"common"}`),
		"transfer bad item":       `{"kind":"elected_transfer","account":"A1","security":"S1","date":"2025-06-02","units":"1","currency":"CAD","fmv":"1","elected_amount":"1","receive":[{"security":"S9","units":"1","fmv":"1"}],"attest":"x"}`,
	}
	for name, line := range cases {
		_, err := ReadAll(strings.NewReader(line))
		if !cite.IsCode(err, cite.ErrInvalidEvent) {
			t.Errorf("%s: err = %v, want %s", name, err, cite.ErrInvalidEvent)
		}
		if err != nil && strings.Contains(name, "receive") && !strings.Contains(err.Error(), "receive") {
			t.Errorf("%s: error does not name the receive key: %v", name, err)
		}
	}
}

// The sample is already canonical: read -> write is byte-identical.
func TestCanonicalRoundTripIsByteStable(t *testing.T) {
	in := readFile(t, "all_kinds.jsonl")
	evs, err := ReadAll(bytes.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := WriteAll(&out, evs); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(in, out.Bytes()) {
		t.Errorf("canonical write differs:\n--- in ---\n%s--- out ---\n%s", in, out.Bytes())
	}
}

func TestNormalisesToCanonical(t *testing.T) {
	in := `{"currency":"CAD","kind":"buy","account":"A1","security":"S1","trade_date":"2025-02-03","settlement_date":"2025-02-04","quantity":"100.000","cost":"1000.50","commission":"0.00"}`
	evs, err := ReadAll(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Encode(evs[0])
	if err != nil {
		t.Fatal(err)
	}
	want := `{"kind":"buy","account":"A1","security":"S1","trade_date":"2025-02-03","settlement_date":"2025-02-04","quantity":"100","cost":"1000.5","commission":"0","currency":"CAD"}`
	if string(got) != want {
		t.Errorf("Encode =\n%s\nwant\n%s", got, want)
	}
}

func TestStrictParsing(t *testing.T) {
	buy := func(extra string) string {
		return `{"kind":"buy","account":"A1","security":"S1","trade_date":"2025-02-03","settlement_date":"2025-02-04","quantity":"1","cost":"1","commission":"0","currency":"CAD"` + extra + `}`
	}
	cases := map[string]struct {
		in   string
		code cite.ErrorCode
	}{
		"unknown field":         {buy(`,"price":"10"`), cite.ErrInvalidEvent},
		"duplicate key":         {buy(`,"cost":"2"`), cite.ErrInvalidEvent},
		"trailing data":         {buy(``) + ` {}`, cite.ErrInvalidEvent},
		"trailing garbage":      {buy(``) + `x`, cite.ErrInvalidEvent},
		"not an object":         {`["buy"]`, cite.ErrInvalidEvent},
		"empty object":          {`{}`, cite.ErrInvalidEvent},
		"missing kind":          {`{"id":"T1"}`, cite.ErrInvalidEvent},
		"kind not string":       {`{"kind":1}`, cite.ErrInvalidEvent},
		"unsupported kind":      {`{"kind":"option_buy"}`, cite.ErrUnsupportedEvent},
		"missing commission":    {strings.Replace(buy(``), `,"commission":"0"`, ``, 1), cite.ErrInvalidEvent},
		"amount as number":      {strings.Replace(buy(``), `"cost":"1"`, `"cost":1`, 1), cite.ErrInvalidEvent},
		"amount with exponent":  {strings.Replace(buy(``), `"cost":"1"`, `"cost":"1e3"`, 1), cite.ErrInvalidEvent},
		"negative amount":       {strings.Replace(buy(``), `"cost":"1"`, `"cost":"-1"`, 1), cite.ErrInvalidEvent},
		"9 decimals":            {strings.Replace(buy(``), `"quantity":"1"`, `"quantity":"0.123456789"`, 1), cite.ErrInvalidEvent},
		"bad date":              {strings.Replace(buy(``), `"2025-02-03"`, `"2025-2-3"`, 1), cite.ErrInvalidEvent},
		"null value":            {strings.Replace(buy(``), `"cost":"1"`, `"cost":null`, 1), cite.ErrInvalidEvent},
		"lowercase currency":    {strings.Replace(buy(``), `"currency":"CAD"`, `"currency":"usd"`, 1), cite.ErrInvalidEvent},
		"bool as string":        {`{"kind":"define_security","id":"S2","issuer":"X","class":"c","currency":"USD","specified_foreign_property":"true"}`, cite.ErrInvalidEvent},
		"bool as number":        {`{"kind":"define_security","id":"S2","issuer":"X","class":"c","currency":"USD","specified_foreign_property":1}`, cite.ErrInvalidEvent},
		"unknown location":      {`{"kind":"define_account","id":"A2","taxpayer":"T1","type":"taxable","location":"abroad"}`, cite.ErrInvalidEvent},
		"USD ROC no payment":    {`{"kind":"return_of_capital","security":"S1","record_date":"2025-03-31","per_unit":"1","currency":"USD"}`, cite.ErrInvalidEvent},
		"seq as string":         {`{"kind":"reversal","target":"3"}`, cite.ErrInvalidEvent},
		"seq fractional":        {`{"kind":"reversal","target":3.0}`, cite.ErrInvalidEvent},
		"seq negative":          {`{"kind":"reversal","target":-3}`, cite.ErrInvalidEvent},
		"seq huge":              {`{"kind":"reversal","target":99999999999999999999}`, cite.ErrInvalidEvent},
		"year as string":        {`{"kind":"opening_loss_balance","taxpayer":"T1","year":"2023","amount":"5"}`, cite.ErrInvalidEvent},
		"negative cost":         {`{"kind":"reinvested_distribution","account":"A1","security":"S1","record_date":"2025-12-31","units":"1","amount":"-5","currency":"CAD"}`, cite.ErrInvalidEvent},
		"bad payment date":      {`{"kind":"return_of_capital","security":"S1","record_date":"2025-03-31","per_unit":"1","currency":"CAD","payment_date":"soon"}`, cite.ErrInvalidEvent},
		"registered account":    {`{"kind":"define_account","id":"A1","taxpayer":"T1","type":"tfsa"}`, cite.ErrUnsupportedEvent},
		"empty optional string": {`{"kind":"define_taxpayer","id":"T1","spouse_of":""}`, cite.ErrInvalidEvent},
		"blank line":            {"", cite.ErrInvalidEvent},
		"slip with no box":      {`{"kind":"t3_slip","taxpayer":"T1","year":2025,"issuer":"X"}`, cite.ErrInvalidEvent},
		"slip box as number":    {`{"kind":"t3_slip","taxpayer":"T1","year":2025,"issuer":"X","box_42":1}`, cite.ErrInvalidEvent},
		"slip blank issuer":     {`{"kind":"t3_slip","taxpayer":"T1","year":2025,"issuer":" ","box_21":"1"}`, cite.ErrInvalidEvent},
		"source not object":     {buy(`,"source":"Activities.xlsx"`), cite.ErrInvalidEvent},
		"source unknown key":    {buy(`,"source":{"file":"a.csv","sha256":` + SHA + `,"row":2,"sheet":"1"}`), cite.ErrInvalidEvent},
		"source missing row":    {buy(`,"source":{"file":"a.csv","sha256":` + SHA + `}`), cite.ErrInvalidEvent},
		"source row zero":       {buy(`,"source":{"file":"a.csv","sha256":` + SHA + `,"row":0}`), cite.ErrInvalidEvent},
		"source row as string":  {buy(`,"source":{"file":"a.csv","sha256":` + SHA + `,"row":"2"}`), cite.ErrInvalidEvent},
		"source path":           {buy(`,"source":{"file":"dir/a.csv","sha256":` + SHA + `,"row":2}`), cite.ErrInvalidEvent},
		"source short sha":      {buy(`,"source":{"file":"a.csv","sha256":"abc","row":2}`), cite.ErrInvalidEvent},
		"source uppercase sha":  {buy(`,"source":{"file":"a.csv","sha256":"` + strings.Repeat("AB", 32) + `","row":2}`), cite.ErrInvalidEvent},
		"invalid json":          {`{"kind":`, cite.ErrInvalidEvent},
	}
	for name, c := range cases {
		_, err := ReadAll(strings.NewReader(c.in + "\n"))
		if !cite.IsCode(err, c.code) {
			t.Errorf("%s: err = %v, want %s", name, err, c.code)
		}
	}
}

// SHA is a well-formed source digest.
var SHA = `"` + strings.Repeat("ab", 32) + `"`

// A source object round-trips canonically on any kind and is decoded into
// the event (decision 0040).
func TestSourceRoundTrip(t *testing.T) {
	in := `{"kind":"define_taxpayer","id":"T1","source":{"file":"a.csv","sha256":` + SHA + `,"row":2}}` + "\n" +
		`{"kind":"foreign_cash_receipt","account":"A1","date":"2025-03-31","currency":"USD","amount":"11.36","source":{"file":"Activities.xlsx","sha256":` + SHA + `,"row":17}}` + "\n"
	evs, err := ReadAll(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := event.Source{File: "Activities.xlsx", SHA256: strings.Repeat("ab", 32), Row: 17}
	if got := evs[1].Origin(); got != want {
		t.Errorf("Origin = %+v, want %+v", got, want)
	}
	var out bytes.Buffer
	if err := WriteAll(&out, evs); err != nil {
		t.Fatal(err)
	}
	if out.String() != in {
		t.Errorf("canonical write differs:\n--- in ---\n%s--- out ---\n%s", in, out.String())
	}
}

func TestErrorsNameTheLine(t *testing.T) {
	in := `{"kind":"define_taxpayer","id":"T1"}` + "\n" + `{"kind":"define_taxpayer","id":"T 2"}` + "\n"
	_, err := ReadAll(strings.NewReader(in))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want mention of line 2", err)
	}
}

func TestMissingFinalNewlineIsAccepted(t *testing.T) {
	evs, err := ReadAll(strings.NewReader(`{"kind":"define_taxpayer","id":"T1"}`))
	if err != nil || len(evs) != 1 {
		t.Errorf("got %d events, err %v", len(evs), err)
	}
}

func TestEmptyInput(t *testing.T) {
	evs, err := ReadAll(strings.NewReader(""))
	if err != nil || len(evs) != 0 {
		t.Errorf("empty input: %d events, %v", len(evs), err)
	}
}

func TestNoHTMLEscaping(t *testing.T) {
	e := event.DefineSecurity{ID: "S1", Issuer: "A&B <Holdings>", Class: "common", Currency: "CAD"}
	b, err := Encode(e)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`"A&B <Holdings>"`)) {
		t.Errorf("Encode escaped HTML: %s", b)
	}
}

func FuzzReadAll(f *testing.F) {
	for _, line := range strings.Split(string(readFileF(f, "all_kinds.jsonl")), "\n") {
		if line != "" {
			f.Add(line)
		}
	}
	f.Add(`{"kind":"buy","cost":"1","cost":"2"}`)
	f.Fuzz(func(t *testing.T, line string) {
		evs, err := ReadAll(strings.NewReader(line))
		if err != nil {
			return
		}
		var once bytes.Buffer
		if err := WriteAll(&once, evs); err != nil {
			t.Fatalf("WriteAll after successful read: %v", err)
		}
		again, err := ReadAll(bytes.NewReader(once.Bytes()))
		if err != nil {
			t.Fatalf("re-read of canonical output failed: %v\n%s", err, once.Bytes())
		}
		var twice bytes.Buffer
		if err := WriteAll(&twice, again); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(once.Bytes(), twice.Bytes()) {
			t.Fatalf("canonical form not stable:\n%s\n%s", once.Bytes(), twice.Bytes())
		}
	})
}

func readFileF(f *testing.F, name string) []byte {
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		f.Fatal(err)
	}
	return b
}

// Mutating any key of a corporate-action line is either refused or still
// decodes to a valid event: dropping a required key, replacing a value by
// null, a number or an empty string never slips through as something else.
func TestCorporateActionMutations(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(string(readFile(t, "all_kinds.jsonl"))), "\n")
	optional := map[string]bool{"boot_per_old": true, "boot": true}
	for _, line := range lines[25:] {
		var obj map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			t.Fatal(err)
		}
		for key := range obj {
			if key == "kind" {
				continue
			}
			for name, val := range map[string]string{"dropped": "", "null": "null", "number": "1.5", "empty": `""`, "object": `{}`, "array": `[]`} {
				mutated := map[string]json.RawMessage{}
				for k, v := range obj {
					mutated[k] = v
				}
				if name == "dropped" {
					delete(mutated, key)
				} else {
					mutated[key] = json.RawMessage(val)
				}
				b, _ := json.Marshal(mutated)
				_, err := ReadAll(bytes.NewReader(b))
				if name == "dropped" && optional[key] {
					if err != nil {
						t.Errorf("%s without optional %s: %v", obj["kind"], key, err)
					}
					continue
				}
				if !cite.IsCode(err, cite.ErrInvalidEvent) {
					t.Errorf("%s with %s %s: err = %v, want %s", obj["kind"], key, name, err, cite.ErrInvalidEvent)
				}
			}
		}
	}
}

func TestHistoricalAttestationEncodeRequiresExplicitValidValues(t *testing.T) {
	for _, e := range []event.Event{
		event.AttestSecuritySFP{Security: "S1", Definition: 1, WholeHistory: true},
		event.AttestSecuritySFP{Security: "S1", Definition: 1, WholeHistory: true, SpecifiedForeignProperty: "maybe"},
		event.AttestAccountLocation{Account: "A1", Definition: 1, Location: event.InCanada},
	} {
		if _, err := Encode(e); err == nil {
			t.Fatalf("invalid attestation encoded: %+v", e)
		}
	}
	e := event.AttestSecuritySFP{Security: "S1", Definition: 1, WholeHistory: true, SpecifiedForeignProperty: event.SFPNo}
	encoded, err := Encode(e)
	if err != nil || !bytes.Contains(encoded, []byte(`"specified_foreign_property":false`)) {
		t.Fatalf("explicit false: %s %v", encoded, err)
	}
	parsed, err := ReadAll(bytes.NewReader(encoded))
	if err != nil || len(parsed) != 1 || parsed[0].(event.AttestSecuritySFP) != e {
		t.Fatalf("explicit false did not roundtrip: %+v %v", parsed, err)
	}
}
