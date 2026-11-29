package journal

import (
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/money"
)

func d(s string) date.Date {
	v, err := date.Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

func q(s string) money.Quantity {
	v, err := money.ParseQuantity(s)
	if err != nil {
		panic(err)
	}
	return v
}

func a(s string) money.Amount {
	v, err := money.ParseAmount(s)
	if err != nil {
		panic(err)
	}
	return v
}

func buy(qty, cost string) event.Buy {
	return event.Buy{
		Trade: event.Trade{
			Account: "A1", Security: "S1", TradeDate: d("2025-02-03"), SettlementDate: d("2025-02-04"),
			Quantity: q(qty), Commission: a("0"), Currency: "CAD",
		},
		Cost: a(cost),
	}
}

func sell(qty, proceeds string) event.Sell {
	return event.Sell{
		Trade: event.Trade{
			Account: "A1", Security: "S1", TradeDate: d("2025-06-16"), SettlementDate: d("2025-06-17"),
			Quantity: q(qty), Commission: a("0"), Currency: "CAD",
		},
		Proceeds: a(proceeds),
	}
}

// setup returns a journal with T1, A1 and S1 defined (seq 1..3).
func setup(t *testing.T) *Journal {
	t.Helper()
	j := New()
	for _, e := range []event.Event{
		event.DefineTaxpayer{ID: "T1"},
		event.DefineAccount{ID: "A1", Taxpayer: "T1", Type: event.AccountTaxable},
		event.DefineSecurity{ID: "S1", Issuer: "X", Class: "common", Currency: "CAD"},
	} {
		mustAppend(t, j, e)
	}
	return j
}

func mustAppend(t *testing.T, j *Journal, e event.Event) event.Seq {
	t.Helper()
	s, err := j.Append(e)
	if err != nil {
		t.Fatalf("Append(%s): %v", e.Kind(), err)
	}
	return s
}

func wantCode(t *testing.T, name string, err error, code cite.ErrorCode) {
	t.Helper()
	if !cite.IsCode(err, code) {
		t.Errorf("%s: err = %v, want %s", name, err, code)
	}
}

func TestSequenceNumbers(t *testing.T) {
	j := setup(t)
	s := mustAppend(t, j, buy("100", "1000"))
	if s != 4 || j.Len() != 4 {
		t.Fatalf("seq = %d, len = %d, want 4, 4", s, j.Len())
	}
	for i, e := range j.Entries() {
		if e.Seq != event.Seq(i+1) {
			t.Errorf("entry %d has seq %d", i, e.Seq)
		}
	}
}

func TestAppendValidates(t *testing.T) {
	j := setup(t)
	bad := buy("100", "1000")
	bad.Currency = "usd"
	_, err := j.Append(bad)
	wantCode(t, "lowercase currency", err, cite.ErrInvalidEvent)
	if j.Len() != 3 {
		t.Errorf("failed append changed the journal (len %d)", j.Len())
	}
	if _, err := j.Append(nil); !cite.IsCode(err, cite.ErrInvalidEvent) {
		t.Errorf("nil event err = %v", err)
	}
}

func TestReferencesMustBeDefinedFirst(t *testing.T) {
	j := New()
	_, err := j.Append(event.DefineAccount{ID: "A1", Taxpayer: "T1", Type: event.AccountTaxable})
	wantCode(t, "account before taxpayer", err, cite.ErrBadReference)

	j = setup(t)
	b := buy("1", "1")
	b.Account = "A9"
	_, err = j.Append(b)
	wantCode(t, "unknown account", err, cite.ErrBadReference)

	b = buy("1", "1")
	b.Security = "S9"
	_, err = j.Append(b)
	wantCode(t, "unknown security", err, cite.ErrUnknownSecurity)

	_, err = j.Append(event.Classify{Security: "S9", Classification: event.Capital})
	wantCode(t, "classify unknown security", err, cite.ErrUnknownSecurity)

	_, err = j.Append(event.TickerChange{Security: "S9", Date: d("2025-01-01"), NewTicker: "X"})
	wantCode(t, "ticker change unknown security", err, cite.ErrUnknownSecurity)

	_, err = j.Append(event.DefineTaxpayer{ID: "T2", SpouseOf: "T9"})
	wantCode(t, "spouse of unknown", err, cite.ErrBadReference)
}

func TestDuplicateDefinitions(t *testing.T) {
	j := setup(t)
	_, err := j.Append(event.DefineTaxpayer{ID: "T1"})
	wantCode(t, "dup taxpayer", err, cite.ErrInvalidEvent)
	_, err = j.Append(event.DefineAccount{ID: "A1", Taxpayer: "T1", Type: event.AccountTaxable})
	wantCode(t, "dup account", err, cite.ErrInvalidEvent)
	_, err = j.Append(event.DefineSecurity{ID: "S1", Issuer: "X", Class: "common", Currency: "CAD"})
	wantCode(t, "dup security", err, cite.ErrInvalidEvent)
}

func TestOneSpouse(t *testing.T) {
	j := setup(t)
	mustAppend(t, j, event.DefineTaxpayer{ID: "T2", SpouseOf: "T1"})
	_, err := j.Append(event.DefineTaxpayer{ID: "T3", SpouseOf: "T1"})
	wantCode(t, "second spouse", err, cite.ErrInvalidEvent)
	_, err = j.Append(event.DefineTaxpayer{ID: "T4", SpouseOf: "T2"})
	wantCode(t, "spouse of a spouse", err, cite.ErrInvalidEvent)
}

func TestReversal(t *testing.T) {
	j := setup(t)
	b := mustAppend(t, j, buy("100", "1000"))
	r := mustAppend(t, j, event.Reversal{Target: b})
	if !j.IsReversed(b) || j.IsReversed(r) {
		t.Error("IsReversed")
	}
	// Active excludes the reversed event and the reversal itself.
	for _, e := range j.Active() {
		if e.Seq == b || e.Seq == r {
			t.Errorf("Active contains seq %d", e.Seq)
		}
	}
	if len(j.Active()) != 3 {
		t.Errorf("Active len = %d, want 3", len(j.Active()))
	}
	// History is kept: the reversed event is still in Entries.
	if j.Len() != 5 {
		t.Errorf("Len = %d, want 5 (append-only)", j.Len())
	}
}

func TestBadReversals(t *testing.T) {
	j := setup(t)
	b := mustAppend(t, j, buy("100", "1000"))
	r := mustAppend(t, j, event.Reversal{Target: b})
	cases := map[string]event.Seq{"nonexistent": 99, "already reversed": b, "a reversal": r, "self/future": 7}
	for name, target := range cases {
		_, err := j.Append(event.Reversal{Target: target})
		wantCode(t, name, err, cite.ErrBadReference)
	}
}

func TestCannotReverseReferencedDefinition(t *testing.T) {
	j := setup(t)
	mustAppend(t, j, buy("100", "1000"))
	_, err := j.Append(event.Reversal{Target: 3}) // S1, referenced by the buy
	wantCode(t, "reverse referenced security", err, cite.ErrBadReference)
	_, err = j.Append(event.Reversal{Target: 1}) // T1, referenced by A1
	wantCode(t, "reverse referenced taxpayer", err, cite.ErrBadReference)
}

func TestReversedDefinitionCanBeRedefined(t *testing.T) {
	j := setup(t)
	mustAppend(t, j, event.Reversal{Target: 3}) // S1 not referenced yet
	b := buy("1", "1")
	if _, err := j.Append(b); !cite.IsCode(err, cite.ErrUnknownSecurity) {
		t.Errorf("buy of reversed security err = %v", err)
	}
	mustAppend(t, j, event.DefineSecurity{ID: "S1", Issuer: "X", Class: "pref", Currency: "CAD"})
	mustAppend(t, j, b)
}

func TestDeclarationMustReferenceSell(t *testing.T) {
	j := setup(t)
	bs := mustAppend(t, j, buy("100", "1000"))
	ss := mustAppend(t, j, sell("100", "600"))
	_, err := j.Append(event.RegisteredRepurchaseDeclaration{Sale: bs, Quantity: q("0")})
	wantCode(t, "declaration on a buy", err, cite.ErrBadReference)
	_, err = j.Append(event.RegisteredRepurchaseDeclaration{Sale: 99, Quantity: q("0")})
	wantCode(t, "declaration on nothing", err, cite.ErrBadReference)
	ds := mustAppend(t, j, event.RegisteredRepurchaseDeclaration{Sale: ss, Quantity: q("0")})
	_, err = j.Append(event.RegisteredRepurchaseDeclaration{Sale: ss, Quantity: q("1")})
	wantCode(t, "second declaration for the same sale", err, cite.ErrInvalidEvent)
	_, err = j.Append(event.Reversal{Target: ss})
	wantCode(t, "reverse a declared sale", err, cite.ErrBadReference)
	mustAppend(t, j, event.Reversal{Target: ds})
	mustAppend(t, j, event.Reversal{Target: ss})
}

func TestOutOfScopeKindRejected(t *testing.T) {
	j := setup(t)
	_, err := j.Append(fakeEvent{})
	wantCode(t, "fake kind", err, cite.ErrUnsupportedEvent)
}

type fakeEvent struct{ event.Sourced }

func (fakeEvent) Kind() event.Kind { return "option_buy" }
func (fakeEvent) Validate() error  { return nil }

func TestEntriesAreCopies(t *testing.T) {
	j := setup(t)
	es := j.Entries()
	es[0].Seq = 42
	es[0].Event = event.DefineTaxpayer{ID: "EVIL"}
	if got := j.Entries()[0]; got.Seq != 1 || got.Event.(event.DefineTaxpayer).ID != "T1" {
		t.Errorf("journal mutated through Entries(): %+v", got)
	}
}

func TestHashChainAndVerify(t *testing.T) {
	j := setup(t)
	mustAppend(t, j, buy("100", "1000"))
	es := j.Entries()
	if err := Verify(es); err != nil {
		t.Fatalf("Verify(clean): %v", err)
	}
	if es[len(es)-1].Hash != j.Head() {
		t.Error("Head != last entry hash")
	}
	if es[1].PrevHash != es[0].Hash {
		t.Error("PrevHash does not chain")
	}

	tampered := j.Entries()
	tampered[3].Event = buy("100", "999")
	if err := Verify(tampered); !errors.Is(err, ErrTampered) {
		t.Errorf("Verify(tampered event) err = %v", err)
	}
	dropped := append(j.Entries()[:1], j.Entries()[2:]...)
	if err := Verify(dropped); !errors.Is(err, ErrTampered) {
		t.Errorf("Verify(dropped entry) err = %v", err)
	}
	reordered := j.Entries()
	reordered[1], reordered[2] = reordered[2], reordered[1]
	if err := Verify(reordered); !errors.Is(err, ErrTampered) {
		t.Errorf("Verify(reordered) err = %v", err)
	}
}

func TestSameEventsSameHead(t *testing.T) {
	first, second := setup(t), setup(t)
	if first.Head() != second.Head() {
		t.Error("identical journals have different heads")
	}
}

func TestT3SlipReferences(t *testing.T) {
	j := setup(t)
	amt := func(s string) *money.Amount { a, _ := money.ParseSignedAmount(s); return &a }
	slip := event.T3Slip{Taxpayer: "T1", Year: 2025, Issuer: "Trust", Security: "S1", Box42: amt("1")}
	mustAppend(t, j, slip)
	mustAppend(t, j, event.T3Slip{Taxpayer: "T1", Year: 2025, Issuer: "Trust", Box21: amt("-2")})
	bad := map[string]event.T3Slip{
		"unknown taxpayer": {Taxpayer: "T9", Year: 2025, Issuer: "Trust", Box42: amt("1")},
		"unknown security": {Taxpayer: "T1", Year: 2025, Issuer: "Trust", Security: "S9", Box42: amt("1")},
	}
	for name, e := range bad {
		if _, err := j.Append(e); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// An event's source is part of it, so it changes the hash chain (decision
// 0040).
func TestSourceEntersHashChain(t *testing.T) {
	plain, sourced := New(), New()
	tp := event.DefineTaxpayer{ID: "T1"}
	mustAppend(t, plain, tp)
	mustAppend(t, sourced, event.WithSource(tp, event.Source{File: "a.csv", SHA256: strings.Repeat("ab", 32), Row: 2}))
	if plain.Head() == sourced.Head() {
		t.Error("source did not change the journal head")
	}
	_, err := New().Append(event.WithSource(tp, event.Source{File: "a.csv", SHA256: "x", Row: 2}))
	if !cite.IsCode(err, cite.ErrInvalidEvent) {
		t.Errorf("bad source: err = %v, want %s", err, cite.ErrInvalidEvent)
	}
}

// The public API has no way to change or remove a stored entry.
func TestNoMutatingMethods(t *testing.T) {
	allowed := map[string]bool{
		"Append": true, "Entries": true, "Len": true, "Head": true, "Get": true,
		"IsReversed": true, "Active": true,
	}
	typ := reflect.TypeFor[*Journal]()
	var names []string
	for i := range typ.NumMethod() {
		names = append(names, typ.Method(i).Name)
	}
	sort.Strings(names)
	for _, n := range names {
		if !allowed[n] {
			t.Errorf("unexpected exported method %s; the journal must stay append-only", n)
		}
	}
}

func TestGet(t *testing.T) {
	j := setup(t)
	if e, ok := j.Get(2); !ok || e.Event.Kind() != event.KindDefineAccount {
		t.Errorf("Get(2) = %+v, %v", e, ok)
	}
	if _, ok := j.Get(0); ok {
		t.Error("Get(0) should not exist")
	}
	if _, ok := j.Get(99); ok {
		t.Error("Get(99) should not exist")
	}
}

func TestNewKindReferences(t *testing.T) {
	j := setup(t) // T1, A1, S1
	valid := []event.Event{
		event.ReturnOfCapital{Security: "S1", RecordDate: d("2025-03-31"), PerUnit: a("1"), Currency: "CAD"},
		event.ReinvestedDistribution{Account: "A1", Security: "S1", RecordDate: d("2025-12-31"), Units: q("1"), Amount: a("10"), Currency: "CAD"},
		event.Split{Security: "S1", Date: d("2025-06-25"), New: q("2"), Old: q("1")},
		event.FractionalCash{Account: "A1", Security: "S1", Date: d("2025-07-02"), Proceeds: a("1"), Currency: "CAD"},
		event.OpeningPool{Taxpayer: "T1", Security: "S1", Date: d("2024-12-31"), Units: q("1"), ACB: a("1"), Attestation: "x"},
		event.OpeningLossBalance{Taxpayer: "T1", Year: 2023, Amount: a("1")},
	}
	for _, e := range valid {
		mustAppend(t, j, e)
	}
	bad := map[string]struct {
		e    event.Event
		code cite.ErrorCode
	}{
		"ROC unknown security":      {event.ReturnOfCapital{Security: "S9", RecordDate: d("2025-03-31"), PerUnit: a("1"), Currency: "CAD"}, cite.ErrUnknownSecurity},
		"split unknown security":    {event.Split{Security: "S9", Date: d("2025-06-25"), New: q("2"), Old: q("1")}, cite.ErrUnknownSecurity},
		"reinvest unknown account":  {event.ReinvestedDistribution{Account: "A9", Security: "S1", RecordDate: d("2025-12-31"), Units: q("1"), Amount: a("1"), Currency: "CAD"}, cite.ErrBadReference},
		"fraction unknown security": {event.FractionalCash{Account: "A1", Security: "S9", Date: d("2025-07-02"), Proceeds: a("1"), Currency: "CAD"}, cite.ErrUnknownSecurity},
		"opening unknown taxpayer":  {event.OpeningPool{Taxpayer: "T9", Security: "S1", Date: d("2024-12-31"), Units: q("1"), ACB: a("1"), Attestation: "x"}, cite.ErrBadReference},
		"loss unknown taxpayer":     {event.OpeningLossBalance{Taxpayer: "T9", Year: 2023, Amount: a("1")}, cite.ErrBadReference},
	}
	for name, c := range bad {
		_, err := j.Append(c.e)
		wantCode(t, name, err, c.code)
	}
}

// Decision 0034: a foreign cash transfer stays within one taxpayer's
// accounts, and both accounts must exist.
func TestForeignCashTransferReferences(t *testing.T) {
	j := setup(t)
	mustAppend(t, j, event.DefineAccount{ID: "A2", Taxpayer: "T1", Type: event.AccountTaxable, Location: event.OutsideCanada})
	mustAppend(t, j, event.DefineTaxpayer{ID: "T2"})
	mustAppend(t, j, event.DefineAccount{ID: "B1", Taxpayer: "T2", Type: event.AccountTaxable})
	transfer := func(from, to event.AccountID) event.ForeignCashTransfer {
		return event.ForeignCashTransfer{FromAccount: from, ToAccount: to, Date: d("2025-05-01"), Currency: "USD", Amount: a("500")}
	}
	mustAppend(t, j, transfer("A1", "A2"))
	_, err := j.Append(transfer("A1", "B1"))
	wantCode(t, "to another taxpayer", err, cite.ErrInvalidEvent)
	_, err = j.Append(transfer("A1", "Z9"))
	wantCode(t, "to an undefined account", err, cite.ErrBadReference)
	_, err = j.Append(event.ForeignCashReceipt{ForeignCash: event.ForeignCash{Account: "Z9", Date: d("2025-05-01"), Currency: "USD", Amount: a("1")}})
	wantCode(t, "receipt into an undefined account", err, cite.ErrBadReference)
}
