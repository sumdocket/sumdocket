package engine

import (
	"bytes"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/rulepack"
)

const defs = `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
`

func trade(kind, date, qty, amount string) string {
	amtKey := "cost"
	if kind == "sell" {
		amtKey = "proceeds"
	}
	return `{"kind":"` + kind + `","account":"A1","security":"S1","trade_date":"` + date +
		`","settlement_date":"` + date + `","quantity":"` + qty + `","` + amtKey + `":"` + amount +
		`","commission":"0","currency":"CAD"}` + "\n"
}

func load(t *testing.T, jsonl string) []journal.Entry {
	t.Helper()
	evs, err := eventfile.ReadAll(strings.NewReader(jsonl))
	if err != nil {
		t.Fatal(err)
	}
	j := journal.New(eventfile.Encode)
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

// recorder is a handler that records the order and pack of dated events.
type recorder struct {
	seqs  []event.Seq
	years []int
}

func (r *recorder) handle(_ *state, it item) error {
	r.seqs = append(r.seqs, it.entry.Seq)
	r.years = append(r.years, it.pack.Key.TaxYear)
	return nil
}

func withRecorder(r *recorder) config {
	c := defaultConfig()
	c.handlers = []handler{r.handle}
	return c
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
	r := &recorder{}
	if _, err := compute(withRecorder(r), load(t, in), dt(t, "2025-12-31")); err != nil {
		t.Fatal(err)
	}
	want := []event.Seq{6, 7, 5}
	if len(r.seqs) != 3 || r.seqs[0] != want[0] || r.seqs[1] != want[1] || r.seqs[2] != want[2] {
		t.Errorf("order = %v, want %v", r.seqs, want)
	}
}

func TestShuffledInputGivesSameOrder(t *testing.T) {
	in := defs +
		trade("buy", "2025-03-01", "10", "100") +
		trade("buy", "2025-02-01", "10", "100") +
		trade("sell", "2025-02-01", "5", "60") +
		trade("buy", "2025-01-15", "1", "10")
	entries := load(t, in)
	base := &recorder{}
	if _, err := compute(withRecorder(base), entries, dt(t, "2025-12-31")); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 50 {
		shuffled := append([]journal.Entry(nil), entries...)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		got := &recorder{}
		if _, err := compute(withRecorder(got), shuffled, dt(t, "2025-12-31")); err != nil {
			t.Fatal(err)
		}
		if len(got.seqs) != len(base.seqs) {
			t.Fatalf("shuffled order %v, want %v", got.seqs, base.seqs)
		}
		for i := range base.seqs {
			if got.seqs[i] != base.seqs[i] {
				t.Fatalf("shuffled order %v, want %v", got.seqs, base.seqs)
			}
		}
	}
}

// Decision 0004: events dated after the as-of date are not yet known.
func TestEventsAfterAsOfAreNotKnown(t *testing.T) {
	in := defs + trade("buy", "2025-02-01", "10", "100") + trade("sell", "2025-07-02", "10", "120")
	r := &recorder{}
	if _, err := compute(withRecorder(r), load(t, in), dt(t, "2025-07-01")); err != nil {
		t.Fatal(err)
	}
	if len(r.seqs) != 1 || r.seqs[0] != 5 {
		t.Errorf("seen %v, want only [5]", r.seqs)
	}
	r = &recorder{}
	if _, err := compute(withRecorder(r), load(t, in), dt(t, "2025-07-02")); err != nil {
		t.Fatal(err)
	}
	if len(r.seqs) != 2 {
		t.Errorf("as-of on the trade date includes it; seen %v", r.seqs)
	}
}

func TestPackSelectedPerEvent(t *testing.T) {
	in := defs + trade("buy", "2025-12-31", "1", "1") + trade("buy", "2026-01-01", "1", "1")
	r := &recorder{}
	if _, err := compute(withRecorder(r), load(t, in), dt(t, "2026-12-31")); err != nil {
		t.Fatal(err)
	}
	if len(r.years) != 2 || r.years[0] != 2025 || r.years[1] != 2026 {
		t.Errorf("pack years = %v, want [2025 2026]", r.years)
	}
}

func TestNoPackStopsWithNoResult(t *testing.T) {
	in := defs + trade("buy", "2024-06-01", "1", "1")
	res, err := Compute(load(t, in), dt(t, "2025-12-31"))
	if !cite.IsCode(err, cite.ErrPackNotFound) || res != nil {
		t.Errorf("res = %v, err = %v; want nil, %s", res, err, cite.ErrPackNotFound)
	}
}

func TestNoOpPackPassesEventsThrough(t *testing.T) {
	in := defs + trade("buy", "2030-01-01", "1", "1") + trade("buy", "2029-01-01", "1", "1")
	r := &recorder{}
	c := withRecorder(r)
	c.selectPack = func(date.Date) (rulepack.Pack, error) { return rulepack.Pack{}, nil }
	if _, err := compute(c, load(t, in), dt(t, "2030-12-31")); err != nil {
		t.Fatal(err)
	}
	if len(r.seqs) != 2 || r.seqs[0] != 6 || r.seqs[1] != 5 {
		t.Errorf("order = %v, want [6 5]", r.seqs)
	}
}

func TestHandlerErrorGivesNoPartialResult(t *testing.T) {
	c := defaultConfig()
	c.handlers = []handler{func(*state, item) error { return cite.ErrInsufficientUnits.New("boom") }}
	res, err := compute(c, load(t, defs+trade("buy", "2025-01-02", "1", "1")), dt(t, "2025-12-31"))
	if res != nil || !cite.IsCode(err, cite.ErrInsufficientUnits) {
		t.Errorf("res = %v, err = %v", res, err)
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
	with := defs + trade("buy", "2025-02-01", "10", "100") + `{"kind":"reversal","target":5}` + "\n"
	r := &recorder{}
	resWith, err := compute(withRecorder(r), load(t, with), dt(t, "2025-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.seqs) != 0 {
		t.Errorf("reversed event reached handlers: %v", r.seqs)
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
	if err := res.Validate(); err != nil {
		t.Error(err)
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
	var got *state
	c := defaultConfig()
	c.inspect = func(s *state) { got = s }
	if _, err := compute(c, load(t, in), dt(t, "2025-12-31")); err != nil {
		t.Fatal(err)
	}
	if got.ctx.accountOwner["A2"] != "T2" || got.ctx.spouse["T1"] != "T2" || got.ctx.spouse["T2"] != "T1" {
		t.Errorf("context: owners %v, spouse %v", got.ctx.accountOwner, got.ctx.spouse)
	}
	if got.ctx.securities["S1"].Ticker != "XX" {
		t.Error("security not in context")
	}
	if cls := got.ctx.classifications["S1"]; len(cls) != 1 || cls[0].Classification != event.Business {
		t.Errorf("classifications = %v", cls)
	}
}
