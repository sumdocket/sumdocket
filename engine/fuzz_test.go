package engine

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
)

// randomJournal turns fuzz bytes into a valid journal: two spouses with one
// account each, one capital security, then one buy, sell or ticker change per
// four input bytes; slice B adds returns of capital (either sign),
// reinvested distributions and 2:1 splits. Dates move forward 0-19 days per
// event from 2025-01-01, so generation order is processing order. Each sell
// is capped at what its account's owner holds, and a return of capital is
// only emitted while someone holds units; journals therefore reach the rules
// instead of stopping at a refusal. Every sell gets a declaration.
func randomJournal(t *testing.T, data []byte) []journal.Entry {
	t.Helper()
	var b strings.Builder
	b.WriteString(`{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_taxpayer","id":"T2","spouse_of":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_account","id":"A2","taxpayer":"T2","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
`)
	lines := 6
	// emit writes one event line and returns its journal sequence number.
	emit := func(format string, args ...any) int {
		fmt.Fprintf(&b, format+"\n", args...)
		lines++
		return lines
	}
	day, _ := date.Parse("2025-01-01") // cannot fail
	held := map[int]int{}              // units held, by account number
	for i := 0; i+4 <= len(data) && i < 4*40; i += 4 {
		op, acct := data[i]%7, 1+int(data[i+1])%2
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
			emit(`{"kind":"ticker_change","security":"S1","date":"%s","new_ticker":"T%d"}`, day, data[i+2])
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
	// Every denied dollar is either added to replacement ACB or permanently
	// denied, exactly once (decisions 0003, 0009).
	if !denied.Equal(added.Add(permanent)) {
		t.Errorf("denied %s != added %s + permanently denied %s", denied, added, permanent)
	}
}

func FuzzCompute(f *testing.F) {
	f.Add([]byte{0, 0, 10, 100, 1, 1, 10, 50, 0, 3, 10, 90})
	f.Add([]byte{0, 0, 19, 255, 1, 2, 5, 3, 0, 9, 5, 2, 1, 20, 4, 1, 2, 30, 1, 1})
	f.Add(bytes.Repeat([]byte{0, 5, 7, 11, 1, 6, 3, 2}, 10))
	f.Fuzz(func(t *testing.T, data []byte) {
		entries := randomJournal(t, data)
		for _, asOf := range []string{"2025-09-30", "2026-12-31"} {
			first, err := Compute(entries, dt(t, asOf), nil)
			second, err2 := Compute(entries, dt(t, asOf), nil)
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
