// Package eventfile reads and writes the plain-text event file: JSON Lines,
// one event object per line (decision 0017). The format is specified in
// docs/event-file-format.md.
//
// Parsing is strict: unknown keys, duplicate keys, missing required keys,
// null values, blank lines, trailing data, numbers where strings are
// required, and amounts or quantities with more than 8 decimal places are
// all errors. Writing produces a canonical, byte-stable form: keys in a
// fixed order, optional keys omitted when empty, amounts and quantities in
// their shortest exact decimal form, no HTML escaping.
package eventfile

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/money"
)

// maxLine bounds a single event line.
const maxLine = 1 << 20

// ReadAll parses every line of r. It stops at the first error, which names
// the line and keeps the engine error code.
func ReadAll(r io.Reader) ([]event.Event, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), maxLine)
	var out []event.Event
	n := 0
	for sc.Scan() {
		n++
		e, err := parseLine(sc.Bytes())
		if err != nil {
			return nil, atLine(n, err)
		}
		out = append(out, e)
	}
	if err := sc.Err(); err != nil {
		return nil, cite.ErrInvalidEvent.Newf("line %d: %v", n+1, err)
	}
	return out, nil
}

func atLine(n int, err error) error {
	var ce *cite.Error
	if errors.As(err, &ce) {
		return ce.Code.Newf("line %d: %s", n, ce.Detail)
	}
	return cite.ErrInvalidEvent.Newf("line %d: %v", n, err)
}

// object is one decoded JSON object. Its accessors record the first error
// in err and return zero values after that, so a decoder can read every key
// and check err once.
type object struct {
	raw  map[string]json.RawMessage
	used map[string]bool
	err  error
}

func decodeObject(line []byte) (*object, error) {
	if len(bytes.TrimSpace(line)) == 0 {
		return nil, cite.ErrInvalidEvent.New("blank line")
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	tok, err := dec.Token()
	if err != nil {
		return nil, cite.ErrInvalidEvent.Newf("invalid JSON: %v", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, cite.ErrInvalidEvent.New("line must be a JSON object")
	}
	o := &object{raw: map[string]json.RawMessage{}, used: map[string]bool{}}
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil, cite.ErrInvalidEvent.Newf("invalid JSON: %v", err)
		}
		key := kt.(string) // inside an object, a key token is always a string
		if _, dup := o.raw[key]; dup {
			return nil, cite.ErrInvalidEvent.Newf("duplicate key %q", key)
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, cite.ErrInvalidEvent.Newf("invalid JSON value for %q: %v", key, err)
		}
		o.raw[key] = v
	}
	if _, err := dec.Token(); err != nil { // closing '}'
		return nil, cite.ErrInvalidEvent.Newf("invalid JSON: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, cite.ErrInvalidEvent.New("trailing data after the JSON object")
	}
	return o, nil
}

// fail records err as the object's first error.
func (o *object) fail(err error) {
	if o.err == nil {
		o.err = err
	}
}

// str returns a string value. Missing optional keys give "".
func (o *object) str(key string, required bool) string {
	v, ok := o.raw[key]
	if o.err != nil || (!ok && !required) {
		return ""
	}
	if !ok {
		o.fail(cite.ErrInvalidEvent.Newf("missing required key %q", key))
		return ""
	}
	o.used[key] = true
	var s string
	if len(v) == 0 || v[0] != '"' || json.Unmarshal(v, &s) != nil {
		o.fail(cite.ErrInvalidEvent.Newf("key %q must be a JSON string", key))
		return ""
	}
	if s == "" {
		o.fail(cite.ErrInvalidEvent.Newf("key %q must not be empty (omit an optional key instead)", key))
	}
	return s
}

func (o *object) amount(key string) money.Amount {
	s := o.str(key, true)
	if o.err != nil {
		return money.Amount{}
	}
	a, err := money.ParseAmount(s)
	if err != nil {
		o.fail(cite.ErrInvalidEvent.Newf("key %q: %v", key, err))
	}
	return a
}

// signedAmount is amount allowing a leading minus sign.
func (o *object) signedAmount(key string) money.Amount {
	s := o.str(key, true)
	if o.err != nil {
		return money.Amount{}
	}
	a, err := money.ParseSignedAmount(s)
	if err != nil {
		o.fail(cite.ErrInvalidEvent.Newf("key %q: %v", key, err))
	}
	return a
}

func (o *object) quantity(key string) money.Quantity {
	s := o.str(key, true)
	if o.err != nil {
		return money.Quantity{}
	}
	q, err := money.ParseQuantity(s)
	if err != nil {
		o.fail(cite.ErrInvalidEvent.Newf("key %q: %v", key, err))
	}
	return q
}

func (o *object) date(key string) date.Date {
	s := o.str(key, true)
	if o.err != nil {
		return date.Date{}
	}
	d, err := date.Parse(s)
	if err != nil {
		o.fail(cite.ErrInvalidEvent.Newf("key %q: %v", key, err))
	}
	return d
}

// optionalDate is date for a key that may be omitted.
func (o *object) optionalDate(key string) date.Date {
	if _, ok := o.raw[key]; !ok {
		return date.Date{}
	}
	return o.date(key)
}

// optionalSigned returns a signed amount, or nil when the key is omitted.
func (o *object) optionalSigned(key string) *money.Amount {
	if _, ok := o.raw[key]; !ok {
		return nil
	}
	a := o.signedAmount(key)
	return &a
}

func isTrue(v *bool) bool { return v != nil && *v }

func sfpFact(v *bool) event.SFPFact {
	if v == nil {
		return ""
	}
	if *v {
		return event.SFPYes
	}
	return event.SFPNo
}

// optionalBool returns a JSON true or false, or nil when the key is
// omitted.
func (o *object) optionalBool(key string) *bool {
	v, ok := o.raw[key]
	if o.err != nil || !ok {
		return nil
	}
	o.used[key] = true
	if string(v) != "true" && string(v) != "false" {
		o.fail(cite.ErrInvalidEvent.Newf("key %q must be true or false", key))
		return nil
	}
	b := string(v) == "true"
	return &b
}

// positive returns a positive JSON integer with no sign, fraction, exponent
// or leading zero: a journal sequence number or a year.
func (o *object) positive(key string) int64 {
	v, ok := o.raw[key]
	if o.err != nil {
		return 0
	}
	if !ok {
		o.fail(cite.ErrInvalidEvent.Newf("missing required key %q", key))
		return 0
	}
	o.used[key] = true
	n, err := strconv.ParseInt(string(v), 10, 64)
	if err != nil || n <= 0 { // the JSON decoder already rejected "+3" and "03"
		o.fail(cite.ErrInvalidEvent.Newf("key %q must be a positive integer", key))
		return 0
	}
	return n
}

// source returns the optional "source" object (decision 0040): exactly the
// keys file, sha256 and row. Event validation checks the values.
func (o *object) source() event.Source {
	v, ok := o.raw["source"]
	if o.err != nil || !ok {
		return event.Source{}
	}
	o.used["source"] = true
	if len(v) == 0 || v[0] != '{' {
		o.fail(cite.ErrInvalidEvent.New(`key "source" must be a JSON object`))
		return event.Source{}
	}
	in, err := decodeObject(v)
	if err != nil {
		o.fail(cite.ErrInvalidEvent.Newf("key \"source\": %s", detail(err)))
		return event.Source{}
	}
	src := event.Source{File: in.str("file", true), SHA256: in.str("sha256", true), Row: int(in.positive("row"))}
	if in.err != nil {
		o.fail(cite.ErrInvalidEvent.Newf("key \"source\": %s", detail(in.err)))
		return event.Source{}
	}
	for k := range in.raw {
		if !in.used[k] {
			o.fail(cite.ErrInvalidEvent.Newf("key \"source\": unknown key %q", k))
		}
	}
	return src
}

// optionalAmount returns an amount, or nil when the key is omitted.
func (o *object) optionalAmount(key string) *money.Amount {
	if _, ok := o.raw[key]; !ok {
		return nil
	}
	a := o.amount(key)
	return &a
}

// nested decodes the JSON object v found at label, reads it with read, and
// refuses unknown keys, recording any error on o with the label.
func (o *object) nested(label string, v json.RawMessage, read func(*object)) {
	if o.err != nil {
		return
	}
	if len(v) == 0 || v[0] != '{' {
		o.fail(cite.ErrInvalidEvent.Newf("%s must be a JSON object", label))
		return
	}
	in, err := decodeObject(v)
	if err != nil {
		o.fail(cite.ErrInvalidEvent.Newf("%s: %s", label, detail(err)))
		return
	}
	read(in)
	if in.err != nil {
		o.fail(cite.ErrInvalidEvent.Newf("%s: %s", label, detail(in.err)))
		return
	}
	for k := range in.raw {
		if !in.used[k] {
			o.fail(cite.ErrInvalidEvent.Newf("%s: unknown key %q", label, k))
			return
		}
	}
}

// object reads the required JSON object at key with read.
func (o *object) object(key string, read func(*object)) {
	v, ok := o.raw[key]
	if o.err != nil {
		return
	}
	if !ok {
		o.fail(cite.ErrInvalidEvent.Newf("missing required key %q", key))
		return
	}
	o.used[key] = true
	o.nested(fmt.Sprintf("key %q", key), v, read)
}

// list reads the required, non-empty JSON array of objects at key, calling
// read for each item in order.
func (o *object) list(key string, read func(*object)) {
	v, ok := o.raw[key]
	if o.err != nil {
		return
	}
	if !ok {
		o.fail(cite.ErrInvalidEvent.Newf("missing required key %q", key))
		return
	}
	o.used[key] = true
	var items []json.RawMessage
	if len(v) == 0 || v[0] != '[' || json.Unmarshal(v, &items) != nil {
		o.fail(cite.ErrInvalidEvent.Newf("key %q must be a JSON array of objects", key))
		return
	}
	if len(items) == 0 {
		o.fail(cite.ErrInvalidEvent.Newf("key %q must not be empty", key))
		return
	}
	for i, it := range items {
		o.nested(fmt.Sprintf("key %q item %d", key, i+1), it, read)
	}
}

// received reads one {security, units_per_old, fmv_per_unit?,
// allocation_percent?} object.
func received(in *object) event.Received {
	return event.Received{
		Security:    event.SecurityID(in.str("security", true)),
		UnitsPerOld: in.quantity("units_per_old"),
		FMVPerUnit:  in.optionalAmount("fmv_per_unit"),
		Percent:     in.optionalAmount("allocation_percent"),
	}
}

// detail returns an engine error's detail without its code.
func detail(err error) string {
	var ce *cite.Error
	if errors.As(err, &ce) {
		return ce.Detail
	}
	return err.Error()
}

// parseLine parses one event line and validates the event on its own.
func parseLine(line []byte) (event.Event, error) {
	o, err := decodeObject(line)
	if err != nil {
		return nil, err
	}
	kind := o.str("kind", true)
	if o.err != nil {
		return nil, o.err
	}
	if err := event.CheckKind(kind); err != nil {
		return nil, err
	}
	e := decodeKind(event.Kind(kind), o)
	src := o.source()
	if o.err != nil {
		return nil, o.err
	}
	if !src.IsZero() {
		e = event.WithSource(e, src)
	}
	for k := range o.raw {
		if !o.used[k] {
			return nil, cite.ErrInvalidEvent.Newf("unknown key %q", k)
		}
	}
	if err := event.Check(e); err != nil {
		return nil, err
	}
	return e, nil
}

// decodeKind reads the keys of kind k. CheckKind has already accepted k.
func decodeKind(k event.Kind, o *object) event.Event {
	trade := func() event.Trade {
		return event.Trade{
			Account:        event.AccountID(o.str("account", true)),
			Security:       event.SecurityID(o.str("security", true)),
			TradeDate:      o.date("trade_date"),
			SettlementDate: o.date("settlement_date"),
			Quantity:       o.quantity("quantity"),
			Commission:     o.amount("commission"),
			Currency:       o.str("currency", true),
			Classification: event.Classification(o.str("classification", false)),
		}
	}
	cash := func() event.ForeignCash {
		return event.ForeignCash{
			Account:  event.AccountID(o.str("account", true)),
			Date:     o.date("date"),
			Currency: o.str("currency", true),
			Amount:   o.amount("amount"),
			Note:     o.str("note", false),
		}
	}
	switch k {
	case event.KindAttestAccountLocation:
		return event.AttestAccountLocation{Account: event.AccountID(o.str("account", true)), Definition: event.Seq(o.positive("definition")), Location: event.AccountLocation(o.str("location", true)), WholeHistory: isTrue(o.optionalBool("whole_history"))}
	case event.KindAttestSecuritySFP:
		return event.AttestSecuritySFP{Security: event.SecurityID(o.str("security", true)), Definition: event.Seq(o.positive("definition")), SpecifiedForeignProperty: sfpFact(o.optionalBool("specified_foreign_property")), WholeHistory: isTrue(o.optionalBool("whole_history"))}
	case event.KindDefineTaxpayer:
		return event.DefineTaxpayer{
			ID:       event.TaxpayerID(o.str("id", true)),
			SpouseOf: event.TaxpayerID(o.str("spouse_of", false)),
		}
	case event.KindDefineAccount:
		return event.DefineAccount{
			ID:       event.AccountID(o.str("id", true)),
			Taxpayer: event.TaxpayerID(o.str("taxpayer", true)),
			Type:     event.AccountType(o.str("type", true)),
			Location: event.AccountLocation(o.str("location", false)),
		}
	case event.KindDefineSecurity:
		return event.DefineSecurity{
			ID:       event.SecurityID(o.str("id", true)),
			Issuer:   o.str("issuer", true),
			Class:    o.str("class", true),
			Ticker:   o.str("ticker", false),
			Currency: o.str("currency", true),

			SpecifiedForeignProperty: o.optionalBool("specified_foreign_property"),
		}
	case event.KindTickerChange:
		return event.TickerChange{
			Security:  event.SecurityID(o.str("security", true)),
			Date:      o.date("date"),
			NewTicker: o.str("new_ticker", true),
		}
	case event.KindClassify:
		return event.Classify{
			Security:       event.SecurityID(o.str("security", true)),
			Classification: event.Classification(o.str("classification", true)),
		}
	case event.KindBuy:
		return event.Buy{Trade: trade(), Cost: o.amount("cost")}
	case event.KindSell:
		return event.Sell{Trade: trade(), Proceeds: o.amount("proceeds")}
	case event.KindRegisteredRepurchaseDeclaration:
		return event.RegisteredRepurchaseDeclaration{Sale: event.Seq(o.positive("sale")), Quantity: o.quantity("quantity")}
	case event.KindReversal:
		return event.Reversal{Target: event.Seq(o.positive("target"))}
	case event.KindReturnOfCapital:
		return event.ReturnOfCapital{
			Security:    event.SecurityID(o.str("security", true)),
			RecordDate:  o.date("record_date"),
			PerUnit:     o.signedAmount("per_unit"),
			Currency:    o.str("currency", true),
			PaymentDate: o.optionalDate("payment_date"),
		}
	case event.KindReinvestedDistribution:
		return event.ReinvestedDistribution{
			Account:     event.AccountID(o.str("account", true)),
			Security:    event.SecurityID(o.str("security", true)),
			RecordDate:  o.date("record_date"),
			Units:       o.quantity("units"),
			Amount:      o.amount("amount"),
			Currency:    o.str("currency", true),
			PaymentDate: o.optionalDate("payment_date"),
		}
	case event.KindSplit:
		return event.Split{
			Security: event.SecurityID(o.str("security", true)),
			Date:     o.date("date"),
			New:      o.quantity("new"),
			Old:      o.quantity("old"),
		}
	case event.KindFractionalCash:
		return event.FractionalCash{
			Account:  event.AccountID(o.str("account", true)),
			Security: event.SecurityID(o.str("security", true)),
			Date:     o.date("date"),
			Proceeds: o.amount("proceeds"),
			Currency: o.str("currency", true),
		}
	case event.KindOpeningPool:
		return event.OpeningPool{
			Taxpayer:    event.TaxpayerID(o.str("taxpayer", true)),
			Account:     event.AccountID(o.str("account", false)),
			Security:    event.SecurityID(o.str("security", true)),
			Date:        o.date("date"),
			Units:       o.quantity("units"),
			ACB:         o.amount("acb"),
			Attestation: o.str("attestation", true),
		}
	case event.KindOpeningLossBalance:
		return event.OpeningLossBalance{
			Taxpayer: event.TaxpayerID(o.str("taxpayer", true)),
			Year:     int(o.positive("year")),
			Amount:   o.amount("amount"),
		}
	case event.KindFXConversion:
		return event.FXConversion{
			Account:      event.AccountID(o.str("account", true)),
			Date:         o.date("date"),
			FromCurrency: o.str("from_currency", true),
			FromAmount:   o.amount("from_amount"),
			ToCurrency:   o.str("to_currency", true),
			ToAmount:     o.amount("to_amount"),
		}
	case event.KindForeignCashReceipt:
		return event.ForeignCashReceipt{ForeignCash: cash()}
	case event.KindForeignCashPayment:
		return event.ForeignCashPayment{ForeignCash: cash()}
	case event.KindForeignCashTransfer:
		return event.ForeignCashTransfer{
			FromAccount: event.AccountID(o.str("from_account", true)),
			ToAccount:   event.AccountID(o.str("to_account", true)),
			Date:        o.date("date"),
			Currency:    o.str("currency", true),
			Amount:      o.amount("amount"),
		}
	case event.KindT3Slip:
		return event.T3Slip{
			Taxpayer: event.TaxpayerID(o.str("taxpayer", true)),
			Year:     int(o.positive("year")),
			Issuer:   o.str("issuer", true),
			Security: event.SecurityID(o.str("security", false)),
			Box42:    o.optionalSigned("box_42"),
			Box21:    o.optionalSigned("box_21"),
		}
	case event.KindReorganization:
		e := event.Reorganization{
			Route:    event.Route(o.str("route", true)),
			Security: event.SecurityID(o.str("security", true)),
			Date:     o.date("date"),
			Currency: o.str("currency", true),
		}
		o.list("receive", func(in *object) { e.Receive = append(e.Receive, received(in)) })
		e.BootPerOld = o.optionalAmount("boot_per_old")
		e.Attest = o.str("attest", true)
		return e
	case event.KindElectedTransfer:
		e := event.ElectedTransfer{
			Account:       event.AccountID(o.str("account", true)),
			Security:      event.SecurityID(o.str("security", true)),
			Date:          o.date("date"),
			Units:         o.quantity("units"),
			Currency:      o.str("currency", true),
			FMV:           o.amount("fmv"),
			ElectedAmount: o.amount("elected_amount"),
		}
		o.list("receive", func(in *object) {
			e.Receive = append(e.Receive, event.TransferReceived{
				Security: event.SecurityID(in.str("security", true)),
				Units:    in.quantity("units"),
				FMV:      in.amount("fmv"),
				Type:     event.ShareType(in.str("type", true)),
			})
		})
		e.Boot = o.optionalAmount("boot")
		e.Attest = o.str("attest", true)
		return e
	case event.KindSpinOff:
		e := event.SpinOff{
			Security: event.SecurityID(o.str("security", true)),
			Date:     o.date("date"),
			Currency: o.str("currency", true),
		}
		o.object("receive", func(in *object) { e.Receive = received(in) })
		e.OriginalFMVPerUnit = o.amount("original_fmv_per_unit")
		e.Attest = o.str("attest", true)
		return e
	case event.KindSpinOffElection:
		return event.SpinOffElection{
			Taxpayer: event.TaxpayerID(o.str("taxpayer", true)),
			SpinOff:  event.Seq(o.positive("spin_off")),
			Year:     int(o.positive("year")),
			Attest:   o.str("attest", true),
		}
	case event.KindRolloverElectionOut:
		return event.RolloverElectionOut{
			Taxpayer:       event.TaxpayerID(o.str("taxpayer", true)),
			Reorganization: event.Seq(o.positive("reorganization")),
			Attest:         o.str("attest", true),
		}
	default: // event.KindOpeningForeignCash
		return event.OpeningForeignCash{
			Account:     event.AccountID(o.str("account", true)),
			Date:        o.date("date"),
			Currency:    o.str("currency", true),
			Amount:      o.amount("amount"),
			ACB:         o.amount("acb"),
			Attestation: o.str("attestation", true),
		}
	}
}

// kv is one key/value pair of the canonical output, in order.
type kv struct {
	key string
	val any // string, int64 for integers, *bool, *money.Amount, []kv (an object) or [][]kv (an array of objects)
	opt bool
}

// optDate renders an optional date as "" when absent.
func optDate(d date.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.String()
}

func pairs(e event.Event) ([]kv, error) {
	switch e := e.(type) {
	case event.AttestAccountLocation:
		if err := event.Check(e); err != nil {
			return nil, err
		}
		return []kv{{"account", string(e.Account), false}, {"definition", int64(e.Definition), false}, {"location", string(e.Location), false}, {"whole_history", e.WholeHistory, false}}, nil
	case event.AttestSecuritySFP:
		if err := event.Check(e); err != nil {
			return nil, err
		}
		return []kv{{"security", string(e.Security), false}, {"definition", int64(e.Definition), false}, {"specified_foreign_property", e.SpecifiedForeignProperty == event.SFPYes, false}, {"whole_history", e.WholeHistory, false}}, nil
	case event.DefineTaxpayer:
		return []kv{{"id", string(e.ID), false}, {"spouse_of", string(e.SpouseOf), true}}, nil
	case event.DefineAccount:
		return []kv{{"id", string(e.ID), false}, {"taxpayer", string(e.Taxpayer), false}, {"type", string(e.Type), false},
			{"location", string(e.Location), true}}, nil
	case event.DefineSecurity:
		return []kv{{"id", string(e.ID), false}, {"issuer", e.Issuer, false}, {"class", e.Class, false},
			{"ticker", e.Ticker, true}, {"currency", e.Currency, false},
			{"specified_foreign_property", e.SpecifiedForeignProperty, true}}, nil
	case event.TickerChange:
		return []kv{{"security", string(e.Security), false}, {"date", e.Date.String(), false}, {"new_ticker", e.NewTicker, false}}, nil
	case event.Classify:
		return []kv{{"security", string(e.Security), false}, {"classification", string(e.Classification), false}}, nil
	case event.Buy:
		return []kv{{"account", string(e.Account), false}, {"security", string(e.Security), false},
			{"trade_date", e.TradeDate.String(), false}, {"settlement_date", e.SettlementDate.String(), false},
			{"quantity", e.Quantity.Exact(), false}, {"cost", e.Cost.Exact(), false},
			{"commission", e.Commission.Exact(), false}, {"currency", e.Currency, false},
			{"classification", string(e.Classification), true}}, nil
	case event.Sell:
		return []kv{{"account", string(e.Account), false}, {"security", string(e.Security), false},
			{"trade_date", e.TradeDate.String(), false}, {"settlement_date", e.SettlementDate.String(), false},
			{"quantity", e.Quantity.Exact(), false}, {"proceeds", e.Proceeds.Exact(), false},
			{"commission", e.Commission.Exact(), false}, {"currency", e.Currency, false},
			{"classification", string(e.Classification), true}}, nil
	case event.RegisteredRepurchaseDeclaration:
		return []kv{{"sale", int64(e.Sale), false}, {"quantity", e.Quantity.Exact(), false}}, nil
	case event.Reversal:
		return []kv{{"target", int64(e.Target), false}}, nil
	case event.ReturnOfCapital:
		return []kv{{"security", string(e.Security), false}, {"record_date", e.RecordDate.String(), false},
			{"per_unit", e.PerUnit.Exact(), false}, {"currency", e.Currency, false},
			{"payment_date", optDate(e.PaymentDate), true}}, nil
	case event.ReinvestedDistribution:
		return []kv{{"account", string(e.Account), false}, {"security", string(e.Security), false},
			{"record_date", e.RecordDate.String(), false}, {"units", e.Units.Exact(), false},
			{"amount", e.Amount.Exact(), false}, {"currency", e.Currency, false},
			{"payment_date", optDate(e.PaymentDate), true}}, nil
	case event.Split:
		return []kv{{"security", string(e.Security), false}, {"date", e.Date.String(), false},
			{"new", e.New.Exact(), false}, {"old", e.Old.Exact(), false}}, nil
	case event.FractionalCash:
		return []kv{{"account", string(e.Account), false}, {"security", string(e.Security), false},
			{"date", e.Date.String(), false}, {"proceeds", e.Proceeds.Exact(), false}, {"currency", e.Currency, false}}, nil
	case event.OpeningPool:
		return []kv{{"taxpayer", string(e.Taxpayer), false}, {"account", string(e.Account), true}, {"security", string(e.Security), false},
			{"date", e.Date.String(), false}, {"units", e.Units.Exact(), false}, {"acb", e.ACB.Exact(), false},
			{"attestation", e.Attestation, false}}, nil
	case event.OpeningLossBalance:
		return []kv{{"taxpayer", string(e.Taxpayer), false}, {"year", int64(e.Year), false},
			{"amount", e.Amount.Exact(), false}}, nil
	case event.FXConversion:
		return []kv{{"account", string(e.Account), false}, {"date", e.Date.String(), false},
			{"from_currency", e.FromCurrency, false}, {"from_amount", e.FromAmount.Exact(), false},
			{"to_currency", e.ToCurrency, false}, {"to_amount", e.ToAmount.Exact(), false}}, nil
	case event.ForeignCashReceipt:
		return cashPairs(e.ForeignCash), nil
	case event.ForeignCashPayment:
		return cashPairs(e.ForeignCash), nil
	case event.ForeignCashTransfer:
		return []kv{{"from_account", string(e.FromAccount), false}, {"to_account", string(e.ToAccount), false},
			{"date", e.Date.String(), false}, {"currency", e.Currency, false}, {"amount", e.Amount.Exact(), false}}, nil
	case event.OpeningForeignCash:
		return []kv{{"account", string(e.Account), false}, {"date", e.Date.String(), false},
			{"currency", e.Currency, false}, {"amount", e.Amount.Exact(), false}, {"acb", e.ACB.Exact(), false},
			{"attestation", e.Attestation, false}}, nil
	case event.T3Slip:
		return []kv{{"taxpayer", string(e.Taxpayer), false}, {"year", int64(e.Year), false}, {"issuer", e.Issuer, false},
			{"security", string(e.Security), true}, {"box_42", e.Box42, true}, {"box_21", e.Box21, true}}, nil
	case event.Reorganization:
		var items [][]kv
		for _, r := range e.Receive {
			items = append(items, receivedPairs(r))
		}
		return []kv{{"route", string(e.Route), false}, {"security", string(e.Security), false},
			{"date", e.Date.String(), false}, {"currency", e.Currency, false}, {"receive", items, false},
			{"boot_per_old", e.BootPerOld, true}, {"attest", e.Attest, false}}, nil
	case event.ElectedTransfer:
		var items [][]kv
		for _, r := range e.Receive {
			items = append(items, []kv{{"security", string(r.Security), false}, {"units", r.Units.Exact(), false},
				{"fmv", r.FMV.Exact(), false}, {"type", string(r.Type), false}})
		}
		return []kv{{"account", string(e.Account), false}, {"security", string(e.Security), false},
			{"date", e.Date.String(), false}, {"units", e.Units.Exact(), false}, {"currency", e.Currency, false},
			{"fmv", e.FMV.Exact(), false}, {"elected_amount", e.ElectedAmount.Exact(), false},
			{"receive", items, false}, {"boot", e.Boot, true}, {"attest", e.Attest, false}}, nil
	case event.SpinOff:
		return []kv{{"security", string(e.Security), false}, {"date", e.Date.String(), false},
			{"currency", e.Currency, false}, {"receive", receivedPairs(e.Receive), false},
			{"original_fmv_per_unit", e.OriginalFMVPerUnit.Exact(), false}, {"attest", e.Attest, false}}, nil
	case event.SpinOffElection:
		return []kv{{"taxpayer", string(e.Taxpayer), false}, {"spin_off", int64(e.SpinOff), false},
			{"year", int64(e.Year), false}, {"attest", e.Attest, false}}, nil
	case event.RolloverElectionOut:
		return []kv{{"taxpayer", string(e.Taxpayer), false}, {"reorganization", int64(e.Reorganization), false},
			{"attest", e.Attest, false}}, nil
	default:
		return nil, fmt.Errorf("eventfile: cannot encode event kind %q", e.Kind())
	}
}

func receivedPairs(r event.Received) []kv {
	return []kv{{"security", string(r.Security), false}, {"units_per_old", r.UnitsPerOld.Exact(), false},
		{"fmv_per_unit", r.FMVPerUnit, true}, {"allocation_percent", r.Percent, true}}
}

func cashPairs(c event.ForeignCash) []kv {
	return []kv{{"account", string(c.Account), false}, {"date", c.Date.String(), false},
		{"currency", c.Currency, false}, {"amount", c.Amount.Exact(), false}, {"note", c.Note, true}}
}

// Encode returns the canonical one-line encoding of e, without a trailing
// newline. It is the encoder the journal hash chain is computed over.
func Encode(e event.Event) ([]byte, error) {
	if e == nil {
		return nil, errors.New("eventfile: nil event")
	}
	ps, err := pairs(e)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(`{"kind":`)
	writeString(&b, string(e.Kind()))
	writePairs(&b, ps)
	if src := e.Origin(); !src.IsZero() {
		b.WriteString(`,"source":{"file":`)
		writeString(&b, src.File)
		b.WriteString(`,"sha256":`)
		writeString(&b, src.SHA256)
		b.WriteString(`,"row":`)
		b.WriteString(strconv.Itoa(src.Row))
		b.WriteByte('}')
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// writePairs writes ps as ",key:value" members, skipping absent optional
// values.
func writePairs(b *bytes.Buffer, ps []kv) {
	for _, p := range ps {
		if s, isStr := p.val.(string); isStr && p.opt && s == "" {
			continue
		}
		if v, isBool := p.val.(*bool); isBool && v == nil {
			continue
		}
		if a, isAmount := p.val.(*money.Amount); isAmount && a == nil {
			continue
		}
		b.WriteByte(',')
		writeString(b, p.key)
		b.WriteByte(':')
		switch v := p.val.(type) {
		case string:
			writeString(b, v)
		case int64:
			b.WriteString(strconv.FormatInt(v, 10))
		case bool:
			b.WriteString(strconv.FormatBool(v))
		case *bool:
			b.WriteString(strconv.FormatBool(*v))
		case *money.Amount:
			writeString(b, v.Exact())
		case []kv:
			writeObject(b, v)
		case [][]kv:
			b.WriteByte('[')
			for i, o := range v {
				if i > 0 {
					b.WriteByte(',')
				}
				writeObject(b, o)
			}
			b.WriteByte(']')
		}
	}
}

// writeObject writes ps as a JSON object.
func writeObject(b *bytes.Buffer, ps []kv) {
	var in bytes.Buffer
	writePairs(&in, ps)
	b.WriteByte('{')
	b.Write(in.Bytes()[1:]) // drop the leading comma; an object always has a required key
	b.WriteByte('}')
}

func writeString(b *bytes.Buffer, s string) {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)       // cannot fail for a string
	b.Truncate(b.Len() - 1) // drop Encode's trailing newline
}

// WriteAll writes events in canonical form, one per line.
func WriteAll(w io.Writer, events []event.Event) error {
	for i, e := range events {
		b, err := Encode(e)
		if err != nil {
			return fmt.Errorf("event %d: %w", i+1, err)
		}
		b = append(b, '\n')
		if _, err := w.Write(b); err != nil {
			return err
		}
	}
	return nil
}
