// Package mapped imports a CSV export through a user-written schema that
// names the column holding each field (decision 0044). It proposes only
// buys and sells; anything richer needs a broker importer built from
// evidence.
//
// A schema file is "key: value" lines; "#" starts a comment:
//
//	schema: example-broker-v1          # a name, shown in flags
//	date-column: Trade Date
//	date-format: 01/02/2006            # a Go reference layout; never guessed
//	settlement-column: Settle Date     # optional; defaults to the trade date
//	action-column: Type
//	action Buy: buy                    # action <value>: buy | sell | skip
//	account-column: Account
//	symbol-column: Ticker
//	quantity-column: Shares
//	amount-column: Gross               # the trade's stated total, before commission
//	commission-column: Fees            # optional; defaults to 0
//	commission-currency-column: Fee Ccy  # optional
//	currency-column: Currency
//
// Signs are ignored: quantity, amount and commission are taken as
// magnitudes, and the action says which side the trade is on.
package mapped

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/money"
)

// Schema is a parsed schema file.
type Schema struct {
	Name    string
	columns map[string]string // field key -> column name
	format  string
	actions map[string]string // broker value -> buy, sell or skip
}

var (
	required = []string{"date-column", "action-column", "account-column", "symbol-column",
		"quantity-column", "amount-column", "currency-column"}
	optional = []string{"settlement-column", "commission-column", "commission-currency-column"}
)

// ParseSchema reads a schema file. Errors name the line.
func ParseSchema(r io.Reader) (*Schema, error) {
	s := &Schema{columns: map[string]string{}, actions: map[string]string{}}
	seen := map[string]bool{}
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		line, _, _ := strings.Cut(sc.Text(), "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		i := strings.LastIndex(line, ":")
		if i < 0 {
			return nil, fmt.Errorf("schema line %d: want \"key: value\", got %q", n, line)
		}
		key, value := strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:])
		if value == "" {
			return nil, fmt.Errorf("schema line %d: %q has no value", n, key)
		}
		if seen[key] {
			return nil, fmt.Errorf("schema line %d: %q is given twice", n, key)
		}
		seen[key] = true
		switch broker, isAction := strings.CutPrefix(key, "action "); {
		case isAction:
			if value != "buy" && value != "sell" && value != "skip" {
				return nil, fmt.Errorf("schema line %d: action %q maps to %q; want buy, sell or skip (decision 0044)", n, broker, value)
			}
			s.actions[strings.TrimSpace(broker)] = value
		case key == "schema":
			s.Name = value
		case key == "date-format":
			s.format = value
		case slices.Contains(required, key) || slices.Contains(optional, key):
			s.columns[key] = value
		default:
			return nil, fmt.Errorf("schema line %d: unknown key %q", n, key)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("schema line %d: %w", n+1, err)
	}
	for _, k := range slices.Concat([]string{"schema", "date-format"}, required) {
		if !seen[k] {
			return nil, fmt.Errorf("schema: %q is required", k)
		}
	}
	if len(s.actions) == 0 {
		return nil, errors.New("schema: at least one \"action <value>: buy|sell|skip\" line is required")
	}
	return s, nil
}

// Import reads a CSV export through s and records every data row on a
// proposal. It returns an error, proposing nothing, when the file is not
// CSV or lacks a column the schema names.
func Import(f importer.File, data []byte, s *Schema, m *importer.Map) (*importer.Proposal, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = -1
	head, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("mapped: no header: %w", err)
	}
	index := map[string]int{}
	for i, name := range head {
		if _, dup := index[name]; dup {
			return nil, fmt.Errorf("mapped: column %q appears twice in the header", name)
		}
		index[name] = i
	}
	col := map[string]int{}
	for key, name := range s.columns {
		i, ok := index[name]
		if !ok {
			return nil, fmt.Errorf("mapped: schema %s names column %q (%s), which the file does not have", s.Name, name, key)
		}
		col[key] = i
	}
	p := importer.NewProposal(f)
	var nums []int
	for {
		fields, err := r.Read()
		if err == io.EOF {
			p.MustSettle(nums)
			return p, nil
		}
		if err != nil {
			return nil, fmt.Errorf("mapped: %w", err)
		}
		line, _ := r.FieldPos(0)
		rw := row{num: line, f: fields, col: col, s: s, width: len(head)}
		p.Settle(line, rw.dispatch(p, m))
		nums = append(nums, line)
	}
}

type row struct {
	num   int
	f     []string
	col   map[string]int
	s     *Schema
	width int
}

// get returns the field's value; "" when the schema does not name it.
func (r row) get(key string) string {
	i, ok := r.col[key]
	if !ok {
		return ""
	}
	return strings.TrimSpace(r.f[i])
}

func (r row) magnitude(key string) (money.Amount, error) {
	s := r.get(key)
	a, err := money.ParseSignedAmount(s)
	if err != nil {
		return money.Amount{}, importer.Flagf("column %q value %q is not a decimal with at most 8 places", r.s.columns[key], s)
	}
	return a.Abs(), nil
}

func (r row) date(key string) (date.Date, error) {
	s := r.get(key)
	t, err := time.Parse(r.s.format, s)
	if err != nil {
		return date.Date{}, importer.Flagf("column %q value %q does not match date-format %s", r.s.columns[key], s, r.s.format)
	}
	return date.Parse(t.Format(time.DateOnly))
}

func (r row) dispatch(p *importer.Proposal, m *importer.Map) error {
	if len(r.f) != r.width {
		return importer.Flagf("row has %d fields, want %d", len(r.f), r.width)
	}
	value := r.get("action-column")
	action, ok := r.s.actions[value]
	switch {
	case !ok:
		return importer.Flagf("%s %q is not mapped in schema %s (decision 0044)", r.s.columns["action-column"], value, r.s.Name)
	case action == "skip":
		p.Skip(r.num, value)
		return nil
	case m.Registered(r.get("account-column")):
		p.Skip(r.num, "registered account ("+value+")")
		return nil
	}
	trade, err := r.date("date-column")
	if err != nil {
		return err
	}
	settle := trade
	if _, ok := r.col["settlement-column"]; ok {
		if settle, err = r.date("settlement-column"); err != nil {
			return err
		}
		if err := importer.CheckSettlement(trade, settle); err != nil {
			return err
		}
	}
	qty, err := r.magnitude("quantity-column")
	if err != nil {
		return err
	}
	amount, err := r.magnitude("amount-column")
	if err != nil {
		return err
	}
	var commission money.Amount
	if _, ok := r.col["commission-column"]; ok {
		if commission, err = r.magnitude("commission-column"); err != nil {
			return err
		}
	}
	currency := r.get("currency-column")
	// A zero commission has no currency to disagree about.
	if c := r.get("commission-currency-column"); c != "" && c != currency && !commission.IsZero() {
		return importer.Flagf("commission currency %s differs from the trade currency %s: not supported until a broker shows the case (decisions 0034, 0044)", c, currency)
	}
	if qty.IsZero() {
		return importer.Flagf("quantity is zero")
	}
	units, _ := money.QuantityOf(qty) // a magnitude is never negative
	account, ok := p.Account(m, r.num, r.get("account-column"))
	if !ok {
		return nil
	}
	security, ok := p.Security(m, r.num, r.get("symbol-column"))
	if !ok {
		return nil
	}
	t := event.Trade{Account: account, Security: security, TradeDate: trade, SettlementDate: settle,
		Quantity: units, Commission: commission, Currency: currency}
	if action == "buy" {
		return p.Propose(event.Buy{Trade: t, Cost: amount}, r.num)
	}
	return p.Propose(event.Sell{Trade: t, Proceeds: amount}, r.num)
}
