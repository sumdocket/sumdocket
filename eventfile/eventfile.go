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
		e, err := ParseLine(sc.Bytes())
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

// object is one decoded JSON object, keys mapped to raw values, with the
// keys that were consumed tracked so leftovers can be reported.
type object struct {
	raw  map[string]json.RawMessage
	used map[string]bool
}

func decodeObject(line []byte) (*object, error) {
	if len(bytes.TrimSpace(line)) == 0 {
		return nil, cite.ErrInvalidEvent.New("blank line")
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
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
		key, ok := kt.(string)
		if !ok {
			return nil, cite.ErrInvalidEvent.New("invalid JSON object key")
		}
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

func (o *object) str(key string, required bool) (string, error) {
	v, ok := o.raw[key]
	if !ok {
		if required {
			return "", cite.ErrInvalidEvent.Newf("missing required key %q", key)
		}
		return "", nil
	}
	o.used[key] = true
	if len(v) == 0 || v[0] != '"' {
		return "", cite.ErrInvalidEvent.Newf("key %q must be a JSON string", key)
	}
	var s string
	if err := json.Unmarshal(v, &s); err != nil {
		return "", cite.ErrInvalidEvent.Newf("key %q: %v", key, err)
	}
	if s == "" {
		return "", cite.ErrInvalidEvent.Newf("key %q must not be empty (omit an optional key instead)", key)
	}
	return s, nil
}

func (o *object) amount(key string) (money.Amount, error) {
	s, err := o.str(key, true)
	if err != nil {
		return money.Amount{}, err
	}
	a, err := money.ParseAmount(s)
	if err != nil {
		return money.Amount{}, cite.ErrInvalidEvent.Newf("key %q: %v", key, err)
	}
	return a, nil
}

func (o *object) quantity(key string) (money.Quantity, error) {
	s, err := o.str(key, true)
	if err != nil {
		return money.Quantity{}, err
	}
	q, err := money.ParseQuantity(s)
	if err != nil {
		return money.Quantity{}, cite.ErrInvalidEvent.Newf("key %q: %v", key, err)
	}
	return q, nil
}

func (o *object) date(key string) (date.Date, error) {
	s, err := o.str(key, true)
	if err != nil {
		return date.Date{}, err
	}
	d, err := date.Parse(s)
	if err != nil {
		return date.Date{}, cite.ErrInvalidEvent.Newf("key %q: %v", key, err)
	}
	return d, nil
}

func (o *object) seq(key string) (event.Seq, error) {
	v, ok := o.raw[key]
	if !ok {
		return 0, cite.ErrInvalidEvent.Newf("missing required key %q", key)
	}
	o.used[key] = true
	// A positive integer literal with no sign, fraction or exponent.
	for i, c := range v {
		if c < '0' || c > '9' || (i == 0 && c == '0') {
			return 0, cite.ErrInvalidEvent.Newf("key %q must be a positive integer", key)
		}
	}
	n, err := strconv.ParseInt(string(v), 10, 64)
	if err != nil || n <= 0 {
		return 0, cite.ErrInvalidEvent.Newf("key %q must be a positive integer", key)
	}
	return event.Seq(n), nil
}

func (o *object) leftovers() error {
	for k := range o.raw {
		if !o.used[k] {
			return cite.ErrInvalidEvent.Newf("unknown key %q", k)
		}
	}
	return nil
}

// ParseLine parses one event line and validates the event on its own.
func ParseLine(line []byte) (event.Event, error) {
	o, err := decodeObject(line)
	if err != nil {
		return nil, err
	}
	kind, err := o.str("kind", true)
	if err != nil {
		return nil, err
	}
	if err := event.CheckKind(kind); err != nil {
		return nil, err
	}
	e, err := decodeKind(event.Kind(kind), o)
	if err != nil {
		return nil, err
	}
	if err := o.leftovers(); err != nil {
		return nil, err
	}
	if err := e.Validate(); err != nil {
		return nil, err
	}
	return e, nil
}

// fields decodes keys in order and stops at the first error.
type fields struct {
	o   *object
	err error
}

func (f *fields) str(key string, required bool) string {
	if f.err != nil {
		return ""
	}
	s, err := f.o.str(key, required)
	f.err = err
	return s
}

func (f *fields) amount(key string) money.Amount {
	if f.err != nil {
		return money.Amount{}
	}
	a, err := f.o.amount(key)
	f.err = err
	return a
}

func (f *fields) quantity(key string) money.Quantity {
	if f.err != nil {
		return money.Quantity{}
	}
	q, err := f.o.quantity(key)
	f.err = err
	return q
}

func (f *fields) date(key string) date.Date {
	if f.err != nil {
		return date.Date{}
	}
	d, err := f.o.date(key)
	f.err = err
	return d
}

func (f *fields) seq(key string) event.Seq {
	if f.err != nil {
		return 0
	}
	s, err := f.o.seq(key)
	f.err = err
	return s
}

func decodeKind(k event.Kind, o *object) (event.Event, error) {
	f := &fields{o: o}
	var e event.Event
	switch k {
	case event.KindDefineTaxpayer:
		e = event.DefineTaxpayer{
			ID:       event.TaxpayerID(f.str("id", true)),
			SpouseOf: event.TaxpayerID(f.str("spouse_of", false)),
		}
	case event.KindDefineAccount:
		e = event.DefineAccount{
			ID:       event.AccountID(f.str("id", true)),
			Taxpayer: event.TaxpayerID(f.str("taxpayer", true)),
			Type:     event.AccountType(f.str("type", true)),
		}
	case event.KindDefineSecurity:
		e = event.DefineSecurity{
			ID:       event.SecurityID(f.str("id", true)),
			Issuer:   f.str("issuer", true),
			Class:    f.str("class", true),
			Ticker:   f.str("ticker", false),
			Currency: f.str("currency", true),
		}
	case event.KindTickerChange:
		e = event.TickerChange{
			Security:  event.SecurityID(f.str("security", true)),
			Date:      f.date("date"),
			NewTicker: f.str("new_ticker", true),
		}
	case event.KindClassify:
		e = event.Classify{
			Security:       event.SecurityID(f.str("security", true)),
			Classification: event.Classification(f.str("classification", true)),
		}
	case event.KindBuy:
		e = event.Buy{
			Account:        event.AccountID(f.str("account", true)),
			Security:       event.SecurityID(f.str("security", true)),
			TradeDate:      f.date("trade_date"),
			SettlementDate: f.date("settlement_date"),
			Quantity:       f.quantity("quantity"),
			Cost:           f.amount("cost"),
			Commission:     f.amount("commission"),
			Currency:       f.str("currency", true),
			Classification: event.Classification(f.str("classification", false)),
		}
	case event.KindSell:
		e = event.Sell{
			Account:        event.AccountID(f.str("account", true)),
			Security:       event.SecurityID(f.str("security", true)),
			TradeDate:      f.date("trade_date"),
			SettlementDate: f.date("settlement_date"),
			Quantity:       f.quantity("quantity"),
			Proceeds:       f.amount("proceeds"),
			Commission:     f.amount("commission"),
			Currency:       f.str("currency", true),
			Classification: event.Classification(f.str("classification", false)),
		}
	case event.KindRegisteredRepurchaseDeclaration:
		e = event.RegisteredRepurchaseDeclaration{
			Sale:     f.seq("sale"),
			Quantity: f.quantity("quantity"),
		}
	case event.KindReversal:
		e = event.Reversal{Target: f.seq("target")}
	default:
		return nil, cite.ErrUnsupportedEvent.Newf("event kind %q", k)
	}
	if f.err != nil {
		return nil, f.err
	}
	return e, nil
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
