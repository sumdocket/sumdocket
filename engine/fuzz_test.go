package engine

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
)

// randomJournal turns fuzz bytes into a valid journal: two spouses with one
// account each, one capital security, then one buy, sell or ticker change per
// four input bytes; slice B adds returns of capital (either sign),
// reinvested distributions and 2:1 splits; slice D adds a USD-priced
// security S2 bought and sold in USD, paid from and into each spouse's
// opening USD cash, and USD-to-CAD conversions; slice C turns some ticker
// changes into reorganizations of S1 into S3 (every route) and spin-offs of
// S4 from S1, elected by T1 on some. Dates move forward 0-19
// days per event from 2025-01-01, so generation order is processing order.
// Each sell is capped at what its account's owner holds, and a return of
// capital is only emitted while someone holds units; journals therefore
// reach the rules instead of stopping at a refusal. Every sell gets a
// declaration. fuzzRates has a USD rate for every day, so no translation is
// refused.
func randomJournal(t *testing.T, data []byte) []journal.Entry {
	t.Helper()
	var b strings.Builder
	b.WriteString(`{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_taxpayer","id":"T2","spouse_of":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_account","id":"A2","taxpayer":"T2","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
{"kind":"define_security","id":"S2","issuer":"Y","class":"common","currency":"USD","specified_foreign_property":true}
{"kind":"classify","security":"S2","classification":"capital"}
{"kind":"define_security","id":"S3","issuer":"Z","class":"common","currency":"CAD"}
{"kind":"classify","security":"S3","classification":"capital"}
{"kind":"define_security","id":"S4","issuer":"W","class":"common","currency":"CAD"}
{"kind":"classify","security":"S4","classification":"capital"}
{"kind":"opening_foreign_cash","account":"A1","date":"2024-12-31","currency":"USD","amount":"1000000","acb":"1350000","attestation":"fuzz"}
{"kind":"opening_foreign_cash","account":"A2","date":"2024-12-31","currency":"USD","amount":"1000000","acb":"1320000","attestation":"fuzz"}
`)
	lines := 14
	// emit writes one event line and returns its journal sequence number.
	emit := func(format string, args ...any) int {
		fmt.Fprintf(&b, format+"\n", args...)
		lines++
		return lines
	}
	day, _ := date.Parse("2025-01-01") // cannot fail
	held := map[int]int{}              // units of S1 held, by account number
	usd := map[int]int{}               // units of S2 held, by account number
	for i := 0; i+4 <= len(data) && i < 4*40; i += 4 {
		op, acct := data[i]%10, 1+int(data[i+1])%2
		qty, amount := 1+int(data[i+2])%20, 1+int(data[i+3])*7%2000
		day = day.AddDays(int(data[i+1]) % 20)
		if day.Year() > 2026 {
			break
		}
		switch op {
		case 0, 1:
			held[acct] += qty
			emit(`{"kind":"buy","account":"A%d","security":"S1","trade_date":"%s","settlement_date":"%s","quantity":"%d","cost":"%d","commission":"1","currency":"CAD"}`,
				acct, day, day, qty, amount)
		case 2:
			qty = min(qty, held[acct])
			if qty == 0 {
				continue
			}
			held[acct] -= qty
			sale := emit(`{"kind":"sell","account":"A%d","security":"S1","trade_date":"%s","settlement_date":"%s","quantity":"%d","proceeds":"%d","commission":"1","currency":"CAD"}`,
				acct, day, day, qty, amount)
			emit(`{"kind":"registered_repurchase_declaration","sale":%d,"quantity":"%d"}`, sale, data[i+3]%3/2)
		case 3:
			switch {
			case data[i+2]%4 == 0 && held[1]+held[2] > 0:
				routes := []string{"51", "85.1", "86", "87", "taxable"}
				route := routes[int(data[i+3])%len(routes)]
				boot := ""
				if route == "86" || route == "taxable" {
					boot = fmt.Sprintf(`,"boot_per_old":"%d"`, 1+int(data[i+3])%7)
				}
				seq := emit(`{"kind":"reorganization","route":"%s","security":"S1","date":"%s","currency":"CAD","receive":[{"security":"S3","units_per_old":"1","fmv_per_unit":"%d"}]%s,"attest":"fuzz"}`,
					route, day, 1+int(data[i+2])%40, boot)
				if route == "taxable" || route == "85.1" {
					emit(`{"kind":"registered_repurchase_declaration","sale":%d,"quantity":"0"}`, seq)
				}
				if route == "85.1" && data[i+3]%2 == 0 {
					emit(`{"kind":"rollover_election_out","taxpayer":"T2","reorganization":%d,"attest":"fuzz"}`, seq)
				}
				held[1], held[2] = 0, 0
			case data[i+2]%4 == 1 && held[1]+held[2] > 0:
				seq := emit(`{"kind":"spin_off","security":"S1","date":"%s","currency":"CAD","receive":{"security":"S4","units_per_old":"0.5","fmv_per_unit":"%d"},"original_fmv_per_unit":"%d","attest":"fuzz"}`,
					day, 1+int(data[i+3])%9, 1+int(data[i+2])%30)
				if data[i+3]%2 == 0 {
					emit(`{"kind":"spin_off_election","taxpayer":"T1","spin_off":%d,"year":%d,"attest":"fuzz"}`, seq, day.Year())
				}
			default:
				emit(`{"kind":"ticker_change","security":"S1","date":"%s","new_ticker":"T%d"}`, day, data[i+2])
			}
		case 4:
			if held[1]+held[2] == 0 {
				continue
			}
			cents := int(data[i+3])%300 - 50 // -$0.50 to $2.49 per unit; never zero below
			if cents == 0 {
				cents = 1
			}
			sign := ""
			if cents < 0 {
				sign, cents = "-", -cents
			}
			emit(`{"kind":"return_of_capital","security":"S1","record_date":"%s","per_unit":"%s%d.%02d","currency":"CAD"}`,
				day, sign, cents/100, cents%100)
		case 5:
			held[acct] += qty
			emit(`{"kind":"reinvested_distribution","account":"A%d","security":"S1","record_date":"%s","units":"%d","amount":"%d","currency":"CAD"}`,
				acct, day, qty, amount)
		case 7:
			usd[acct] += qty
			emit(`{"kind":"buy","account":"A%d","security":"S2","trade_date":"%s","settlement_date":"%s","quantity":"%d","cost":"%d.25","commission":"1","currency":"USD"}`,
				acct, day, day, qty, amount)
		case 8:
			qty = min(qty, usd[acct])
			if qty == 0 {
				continue
			}
			usd[acct] -= qty
			sale := emit(`{"kind":"sell","account":"A%d","security":"S2","trade_date":"%s","settlement_date":"%s","quantity":"%d","proceeds":"%d","commission":"1","currency":"USD"}`,
				acct, day, day, qty, amount)
			emit(`{"kind":"registered_repurchase_declaration","sale":%d,"quantity":"0"}`, sale)
		case 9:
			emit(`{"kind":"fx_conversion","account":"A%d","date":"%s","from_currency":"USD","from_amount":"%d","to_currency":"CAD","to_amount":"%d.5"}`,
				acct, day, qty*10, qty*13)
		default:
			if held[1]+held[2] == 0 {
				continue // a split with no holding is refused (decision 0026)
			}
			held[1], held[2] = 2*held[1], 2*held[2] // 2:1 keeps whole units
			emit(`{"kind":"split","security":"S1","date":"%s","new":"2","old":"1"}`, day)
		}
	}
	evs, err := eventfile.ReadAll(strings.NewReader(b.String()))
	if err != nil {
		t.Fatalf("generator produced an invalid event file: %v\n%s", err, b.String())
	}
	j := journal.New()
	for _, e := range evs {
		if _, err := j.Append(e); err != nil {
			t.Fatalf("generator produced an invalid journal: %v", err)
		}
	}
	return j.Active()
}

// checkInvariants verifies properties every ledger must have.
func checkInvariants(t *testing.T, res *ledger.Result) {
	t.Helper()
	var denied, added, permanent money.Amount
	for _, p := range res.Pools {
		if p.Units.IsZero() && !p.ACB.IsZero() {
			t.Errorf("pool %s/%s has 0 units but ACB %s", p.Taxpayer, p.Security, p.ACB)
		}
		if p.ACB.Sign() < 0 {
			t.Errorf("pool %s/%s has negative ACB %s", p.Taxpayer, p.Security, p.ACB)
		}
		for _, r := range p.Rows {
			if r.Event == "superficial_loss_acb_add" {
				added = added.Add(r.ACBDelta)
			}
			if r.Event == "split" && !r.ACBDelta.IsZero() {
				t.Errorf("seq %d: split changed ACB by %s", r.Seq, r.ACBDelta)
			}
			if r.Event == "return_of_capital" && r.Disposition != nil &&
				(!r.ACBAfter.IsZero() || r.Disposition.GainLoss.Sign() <= 0) {
				t.Errorf("seq %d: return-of-capital excess left ACB %s with gain %s", r.Seq, r.ACBAfter, r.Disposition.GainLoss)
			}
			d := r.Disposition
			if d == nil {
				continue
			}
			if !d.Allowed.Equal(d.GainLoss.Add(d.Denied)) {
				t.Errorf("seq %d: allowed %s != gain/loss %s + denied %s", r.Seq, d.Allowed, d.GainLoss, d.Denied)
			}
			if d.Denied.Sign() < 0 || d.Allowed.Sign() > 0 && !d.Denied.IsZero() {
				t.Errorf("seq %d: denied %s on gain/loss %s", r.Seq, d.Denied, d.GainLoss)
			}
			denied = denied.Add(d.Denied)
			permanent = permanent.Add(d.PermanentlyDenied)
		}
	}
	checkRollovers(t, res)
	// Every denied dollar is either added to replacement ACB or permanently
	// denied, exactly once (decisions 0003, 0009).
	if !denied.Equal(added.Add(permanent)) {
		t.Errorf("denied %s != added %s + permanently denied %s", denied, added, permanent)
	}
	checkCash(t, res)
}

// checkRollovers verifies that a rollover at ACB and an elected spin-off
// move ACB between a taxpayer's pools without creating or losing any
// (decisions 0047, 0049).
func checkRollovers(t *testing.T, res *ledger.Result) {
	t.Helper()
	type key struct {
		seq event.Seq
		tp  event.TaxpayerID
	}
	moved := map[key]money.Amount{}
	for _, p := range res.Pools {
		for _, r := range p.Rows {
			for _, c := range r.Reasons {
				switch c {
				case cite.RolloverConversion, cite.RolloverShareExchange, cite.RolloverAmalgamation, cite.SpinOffElected:
					k := key{r.Seq, p.Taxpayer}
					moved[k] = moved[k].Add(r.ACBDelta)
				}
			}
			if d := r.Disposition; d != nil && slices.Contains(r.Reasons, cite.RolloverShareExchange) && !d.GainLoss.IsZero() {
				t.Errorf("seq %d: a share exchange at ACB has gain %s", r.Seq, d.GainLoss)
			}
		}
	}
	for k, sum := range moved {
		if !sum.IsZero() {
			t.Errorf("seq %d, %s: rollover changed total ACB by %s", k.seq, k.tp, sum)
		}
	}
}

// checkCash verifies the foreign cash pools: no ACB without units, no rule 4
// on currency, and every cash row translated at its own currency's rate is
// exactly rate x amount.
func checkCash(t *testing.T, res *ledger.Result) {
	t.Helper()
	one, _ := money.ParseQuantity("1")
	for _, c := range res.Cash {
		if c.Units.IsZero() && !c.ACB.IsZero() || c.ACB.Sign() < 0 {
			t.Errorf("cash %s/%s: units %s, ACB %s", c.Taxpayer, c.Currency, c.Units, c.ACB)
		}
		for _, r := range c.Rows {
			if d := r.Disposition; d != nil && (!d.Denied.IsZero() || !d.Allowed.Equal(d.GainLoss)) {
				t.Errorf("seq %d: currency disposition %+v; rule 4 is not applied to cash (decision 0028)", r.Seq, d)
			}
			// A row translated at another currency's rate is the receiving side
			// of a foreign-to-foreign conversion: its cost is the CAD value of
			// what was given up (decision 0027 point 3), not its own amount x
			// rate. The generator makes none today; skip them if it ever does.
			if r.FX == nil || r.FX.Currency != c.Currency {
				continue
			}
			foreign, cad := r.UnitsIn, r.ACBDelta
			if d := r.Disposition; d != nil {
				foreign, cad = r.UnitsOut, d.Proceeds
			}
			want, err := foreign.MulQuo(r.FX.Rate, one)
			got, err2 := money.QuantityOf(cad)
			if err != nil || err2 != nil || want.Cmp(got) != 0 {
				t.Errorf("seq %d: CAD %s, want %s x %s (%v %v)", r.Seq, cad, foreign, r.FX.Rate, err, err2)
			}
		}
	}
}

// fuzzRates is a USD rate for every day from 2025-01-01 to 2027-01-31,
// built once.
var fuzzRates = func() func(*testing.T) *fx.Table {
	var table *fx.Table
	return func(t *testing.T) *fx.Table {
		t.Helper()
		if table != nil {
			return table
		}
		var obs []string
		day, _ := date.Parse("2025-01-01")
		for i := 0; day.Year() < 2027 || day.String() <= "2027-01-31"; i++ {
			obs = append(obs, fmt.Sprintf(`{"d":"%s","FXUSDCAD":{"v":"1.%04d"}}`, day, 3000+i%700))
			day = day.AddDays(1)
		}
		f, err := fx.Read("fuzz.json", strings.NewReader(`{"seriesDetail":{"FXUSDCAD":{}},"observations":[`+strings.Join(obs, ",")+`]}`))
		if err != nil {
			t.Fatal(err)
		}
		if table, err = fx.Merge(f); err != nil {
			t.Fatal(err)
		}
		return table
	}
}()

func FuzzCompute(f *testing.F) {
	f.Add([]byte{0, 0, 10, 100, 1, 1, 10, 50, 0, 3, 10, 90})
	f.Add([]byte{0, 0, 19, 255, 1, 2, 5, 3, 0, 9, 5, 2, 1, 20, 4, 1, 2, 30, 1, 1})
	f.Add(bytes.Repeat([]byte{0, 5, 7, 11, 1, 6, 3, 2}, 10))
	f.Add([]byte{7, 0, 10, 100, 8, 2, 5, 50, 9, 3, 3, 4, 7, 1, 4, 200, 8, 4, 10, 10, 9, 5, 6, 7})            // USD buys, sells, conversions
	f.Add([]byte{0, 0, 10, 100, 1, 1, 12, 50, 3, 2, 1, 2, 0, 3, 8, 90, 3, 4, 4, 0, 0, 5, 9, 40, 3, 1, 0, 3}) // spin-off, reorganizations
	f.Fuzz(func(t *testing.T, data []byte) {
		entries := randomJournal(t, data)
		rates := fuzzRates(t)
		for _, asOf := range []string{"2025-09-30", "2026-12-31"} {
			first, err := Compute(entries, dt(t, asOf), rates)
			second, err2 := Compute(entries, dt(t, asOf), rates)
			if (err == nil) != (err2 == nil) {
				t.Fatalf("non-deterministic error: %v vs %v", err, err2)
			}
			if err != nil {
				var ce *cite.Error
				if !errors.As(err, &ce) {
					t.Fatalf("error is not an engine refusal: %v", err)
				}
				continue
			}
			if !bytes.Equal(jsonOf(t, first), jsonOf(t, second)) {
				t.Fatal("identical inputs gave different outputs")
			}
			checkInvariants(t, first)
		}
	})
}
