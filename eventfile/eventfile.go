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

// seq returns a journal sequence number: a positive JSON integer with no
// sign, fraction, exponent or leading zero.
func (o *object) seq(key string) event.Seq {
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
	return event.Seq(n)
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
	if o.err != nil {
		return nil, o.err
	}
	for k := range o.raw {
		if !o.used[k] {
			return nil, cite.ErrInvalidEvent.Newf("unknown key %q", k)
		}
	}
	if err := e.Validate(); err != nil {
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
	switch k {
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
		}
	case event.KindDefineSecurity:
		return event.DefineSecurity{
			ID:       event.SecurityID(o.str("id", true)),
			Issuer:   o.str("issuer", true),
			Class:    o.str("class", true),
			Ticker:   o.str("ticker", false),
			Currency: o.str("currency", true),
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
		return event.RegisteredRepurchaseDeclaration{Sale: o.seq("sale"), Quantity: o.quantity("quantity")}
	default: // event.KindReversal
		return event.Reversal{Target: o.seq("target")}
	}
}

// kv is one key/value pair of the canonical output, in order.
type kv struct {
	key string
	val any // string, or event.Seq for integers
	opt bool
}

func pairs(e event.Event) ([]kv, error) {
	switch e := e.(type) {
	case event.DefineTaxpayer:
		return []kv{{"id", string(e.ID), false}, {"spouse_of", string(e.SpouseOf), true}}, nil
	case event.DefineAccount:
		return []kv{{"id", string(e.ID), false}, {"taxpayer", string(e.Taxpayer), false}, {"type", string(e.Type), false}}, nil
	case event.DefineSecurity:
		return []kv{{"id", string(e.ID), false}, {"issuer", e.Issuer, false}, {"class", e.Class, false},
			{"ticker", e.Ticker, true}, {"currency", e.Currency, false}}, nil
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
		return []kv{{"sale", e.Sale, false}, {"quantity", e.Quantity.Exact(), false}}, nil
	case event.Reversal:
		return []kv{{"target", e.Target, false}}, nil
	default:
		return nil, fmt.Errorf("eventfile: cannot encode event kind %q", e.Kind())
	}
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
	for _, p := range ps {
		if s, isStr := p.val.(string); isStr && p.opt && s == "" {
			continue
		}
		b.WriteByte(',')
		writeString(&b, p.key)
		b.WriteByte(':')
		switch v := p.val.(type) {
		case string:
			writeString(&b, v)
		case event.Seq:
			b.WriteString(strconv.FormatInt(int64(v), 10))
		}
	}
	b.WriteByte('}')
	return b.Bytes(), nil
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
