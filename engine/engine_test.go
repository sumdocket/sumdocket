package engine

import (
	"bytes"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
)

// defs defines T1, A1, S1 and classifies S1 as capital (seq 1-4).
const defs = `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
`

// trade returns one buy or sell line in account A1 for security S1.
func trade(kind, tradeDate, qty, amount string) string {
	amountKey := "cost"
	if kind == "sell" {
		amountKey = "proceeds"
	}
	return `{"kind":"` + kind + `","account":"A1","security":"S1","trade_date":"` + tradeDate +
		`","settlement_date":"` + tradeDate + `","quantity":"` + qty + `","` + amountKey + `":"` + amount +
		`","commission":"0","currency":"CAD"}` + "\n"
}

// load appends the JSON Lines events to a new journal and returns its
// active entries.
func load(t *testing.T, jsonl string) []journal.Entry {
	t.Helper()
	evs, err := eventfile.ReadAll(strings.NewReader(jsonl))
	if err != nil {
		t.Fatal(err)
	}
	j := journal.New()
	for _, e := range evs {
		if _, err := j.Append(e); err != nil {
			t.Fatalf("append %s: %v", e.Kind(), err)
		}
	}
	return j.Active()
}

func dt(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// order returns the sequence numbers of the dated events in processing order.
func order(t *testing.T, entries []journal.Entry, asOf string) []event.Seq {
	t.Helper()
	s, err := newState(entries, dt(t, asOf))
	if err != nil {
		t.Fatal(err)
	}
	var seqs []event.Seq
	for _, it := range s.items {
		seqs = append(seqs, it.entry.Seq)
	}
	return seqs
}

func TestAsOfRequired(t *testing.T) {
	_, err := Compute(load(t, defs), date.Date{})
	if !cite.IsCode(err, cite.ErrAsOfRequired) {
		t.Errorf("err = %v, want %s", err, cite.ErrAsOfRequired)
	}
}

// Decision 0007: trade date, then journal sequence.
func TestOrderingByTradeDateThenSeq(t *testing.T) {
	in := defs +
		trade("buy", "2025-03-01", "10", "100") + // seq 5
		trade("buy", "2025-02-01", "10", "100") + // seq 6
		trade("sell", "2025-02-01", "5", "60") // seq 7
	if got, want := order(t, load(t, in), "2025-12-31"), []event.Seq{6, 7, 5}; !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestShuffledInputGivesSameOrder(t *testing.T) {
	in := defs +
		trade("buy", "2025-03-01", "10", "100") +
		trade("buy", "2025-02-01", "10", "100") +
		trade("sell", "2025-02-01", "5", "60") +
		trade("buy", "2025-01-15", "1", "10")
	entries := load(t, in)
	want := order(t, entries, "2025-12-31")
	rng := rand.New(rand.NewPCG(1, 2))
	for range 50 {
		shuffled := slices.Clone(entries)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		if got := order(t, shuffled, "2025-12-31"); !slices.Equal(got, want) {
			t.Fatalf("shuffled order %v, want %v", got, want)
		}
	}
}

// Decision 0004: events dated after the as-of date are not yet known.
func TestEventsAfterAsOfAreNotKnown(t *testing.T) {
	entries := load(t, defs+trade("buy", "2025-02-01", "10", "100")+trade("sell", "2025-07-02", "10", "120"))
	if got := order(t, entries, "2025-07-01"); !slices.Equal(got, []event.Seq{5}) {
		t.Errorf("as-of before the sale: %v, want [5]", got)
	}
	if got := order(t, entries, "2025-07-02"); !slices.Equal(got, []event.Seq{5, 6}) {
		t.Errorf("as-of on the trade date includes it: %v", got)
	}
}

func TestPackSelectedPerEvent(t *testing.T) {
	s, err := newState(load(t, defs+trade("buy", "2025-12-31", "1", "1")+trade("buy", "2026-01-01", "1", "1")), dt(t, "2026-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.items) != 2 || s.items[0].pack.Key.TaxYear != 2025 || s.items[1].pack.Key.TaxYear != 2026 {
		t.Errorf("pack years wrong: %+v", s.items)
	}
}

func TestNoPackStopsWithNoResult(t *testing.T) {
	res, err := Compute(load(t, defs+trade("buy", "2024-06-01", "1", "1")), dt(t, "2025-12-31"))
	if !cite.IsCode(err, cite.ErrPackNotFound) || res != nil {
		t.Errorf("res = %v, err = %v; want nil, %s", res, err, cite.ErrPackNotFound)
	}
}

func jsonOf(t *testing.T, r *ledger.Result) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := ledger.WriteJSON(&b, r); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestDeterministicOutput(t *testing.T) {
	in := defs + trade("buy", "2025-02-01", "10", "100") + trade("sell", "2025-08-01", "5", "70")
	a, err := Compute(load(t, in), dt(t, "2025-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Compute(load(t, in), dt(t, "2025-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(jsonOf(t, a), jsonOf(t, b)) {
		t.Error("identical inputs gave different outputs")
	}
}

// Decision 0014: an event plus its reversal is the same as no event.
func TestReversalEquivalence(t *testing.T) {
	with := load(t, defs+trade("buy", "2025-02-01", "10", "100")+`{"kind":"reversal","target":5}`+"\n")
	if got := order(t, with, "2025-12-31"); len(got) != 0 {
		t.Errorf("reversed event is still processed: %v", got)
	}
	resWith, err := Compute(with, dt(t, "2025-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	resWithout, err := Compute(load(t, defs), dt(t, "2025-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(jsonOf(t, resWith), jsonOf(t, resWithout)) {
		t.Errorf("event+reversal differs from no event:\n%s\nvs\n%s", jsonOf(t, resWith), jsonOf(t, resWithout))
	}
}

func TestEmptyResultShape(t *testing.T) {
	res, err := Compute(load(t, defs), dt(t, "2025-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(jsonOf(t, res))
	if !strings.Contains(s, `"pools": []`) || !strings.Contains(s, `"excluded": []`) {
		t.Errorf("empty result should serialize empty arrays:\n%s", s)
	}
}

func TestContextIsBuilt(t *testing.T) {
	in := `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_taxpayer","id":"T2","spouse_of":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_account","id":"A2","taxpayer":"T2","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","ticker":"XX","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"business"}
`
	s, err := newState(load(t, in), dt(t, "2025-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	if s.ctx.accountOwner["A2"] != "T2" || s.ctx.spouse["T1"] != "T2" || s.ctx.spouse["T2"] != "T1" {
		t.Errorf("context: owners %v, spouse %v", s.ctx.accountOwner, s.ctx.spouse)
	}
	if s.tickers["S1"] != "XX" {
		t.Error("ticker not recorded")
	}
	if cls := s.ctx.classifications["S1"]; len(cls) != 1 || cls[0].Classification != event.Business {
		t.Errorf("classifications = %v", cls)
	}
}

// Events the journal accepts but the engine does not compute yet are refused
// by name, never ignored.
func TestNotYetComputedKindsAreRefused(t *testing.T) {
	for _, line := range []string{
		`{"kind":"return_of_capital","security":"S1","record_date":"2025-03-31","per_unit":"1","currency":"CAD"}`,
		`{"kind":"reinvested_distribution","account":"A1","security":"S1","record_date":"2025-12-31","units":"1","amount":"10","currency":"CAD"}`,
		`{"kind":"split","security":"S1","date":"2025-06-25","new":"2","old":"1"}`,
		`{"kind":"fractional_cash","account":"A1","security":"S1","date":"2025-07-02","proceeds":"1","currency":"CAD"}`,
		`{"kind":"opening_pool","taxpayer":"T1","security":"S1","date":"2024-12-31","units":"1","acb":"1","attestation":"x"}`,
		`{"kind":"opening_loss_balance","taxpayer":"T1","year":2023,"amount":"1"}`,
	} {
		_, err := Compute(load(t, defs+line+"\n"), dt(t, "2025-12-31"))
		if !cite.IsCode(err, cite.ErrUnsupportedEvent) {
			t.Errorf("%s: err = %v, want %s", line[:40], err, cite.ErrUnsupportedEvent)
		}
	}
}
