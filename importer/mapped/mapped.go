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
//	net-amount-column: Net             # optional; the row is flagged unless it equals amount ± commission
//
// Four optional lines describe how the file is written (decision 0051).
// Each is declared by the person, never guessed, and a file that sets none
// is read exactly as before:
//
//	delimiter: semicolon               # comma (default), semicolon or tab
//	header-row: 3                      # the line holding the column names; lines above it are ignored
//	number-format: 1 234,56            # 1234.56 (default), 1,234.56, 1 234,56, 1.234,56 or 1234,56
//	currency-symbol: $                 # allowed once, before or after an amount or commission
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
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/money"
)

// Schema is a parsed schema file.
type Schema struct {
	Name      string
	columns   map[string]string // field key -> column name
	format    string
	actions   map[string]string // broker value -> buy, sell or skip
	delimiter rune
	headerRow int
	numbers   string // a key of numberFormats; "" is the default, a plain decimal
	symbol    string
}

// DefaultNumberFormat is the number format of a schema that declares none.
const DefaultNumberFormat = "1234.56"

// numberFormats maps each number-format value to its grouping characters
// and decimal mark (decision 0051).
var numberFormats = map[string]struct{ group, decimal string }{
	DefaultNumberFormat: {"", "."},
	"1,234.56":          {",", "."},
	"1 234,56":          {" \u00a0\u202f", ","}, // a space, a no-break space or a narrow no-break space
	"1.234,56":          {".", ","},
	"1234,56":           {"", ","},
}

var delimiters = map[string]rune{"comma": ',', "semicolon": ';', "tab": '\t'}

var (
	required = []string{"date-column", "action-column", "account-column", "symbol-column",
		"quantity-column", "amount-column", "currency-column"}
	optional = []string{"settlement-column", "commission-column", "commission-currency-column", "net-amount-column"}
	// formatKeys describe how the file is written (decision 0051).
	formatKeys = []string{"schema", "date-format", "delimiter", "header-row", "number-format", "currency-symbol"}
)

// fixedKey reports whether key is a schema key rather than an action line.
func fixedKey(key string) bool {
	return slices.Contains(formatKeys, key) || slices.Contains(required, key) || slices.Contains(optional, key)
}

// ParseSchema reads a schema file. Errors name the line.
func ParseSchema(r io.Reader) (*Schema, error) {
	s := &Schema{columns: map[string]string{}, actions: map[string]string{}, delimiter: ',', headerRow: 1}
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
		// A schema key ends at the first colon, so a date layout or column
		// name may hold one; an action line ends at the last, so an action
		// value may (decision 0051).
		i := strings.Index(line, ":")
		if i < 0 {
			return nil, fmt.Errorf("schema line %d: want \"key: value\", got %q", n, line)
		}
		if !fixedKey(strings.TrimSpace(line[:i])) {
			i = strings.LastIndex(line, ":")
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
		case key == "delimiter":
			d, ok := delimiters[value]
			if !ok {
				return nil, fmt.Errorf("schema line %d: delimiter %q; want comma, semicolon or tab (decision 0051)", n, value)
			}
			s.delimiter = d
		case key == "header-row":
			h, err := strconv.Atoi(value)
			if err != nil || h < 1 {
				return nil, fmt.Errorf("schema line %d: header-row %q; want a line number, 1 or more (decision 0051)", n, value)
			}
			s.headerRow = h
		case key == "number-format":
			if _, ok := numberFormats[value]; !ok {
				return nil, fmt.Errorf("schema line %d: number-format %q; want 1234.56, 1,234.56, 1 234,56, 1.234,56 or 1234,56 (decision 0051)", n, value)
			}
			s.numbers = value
		case key == "currency-symbol":
			if strings.ContainsAny(value, "0123456789.,-+ \u00a0\u202f") {
				return nil, fmt.Errorf("schema line %d: currency-symbol %q may not hold digits, signs, spaces, dots or commas (decision 0051)", n, value)
			}
			s.symbol = value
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
	body := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	// Lines above the header are skipped as lines, not read as CSV: a title
	// may hold a stray quote.
	for i := 1; i < s.headerRow; i++ {
		_, rest, ok := bytes.Cut(body, []byte("\n"))
		if !ok {
			return nil, fmt.Errorf("mapped: schema %s puts the header on line %d, but the file has fewer lines", s.Name, s.headerRow)
		}
		body = rest
	}
	r := csv.NewReader(bytes.NewReader(body))
	r.Comma = s.delimiter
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
		line += s.headerRow - 1 // the file's own line number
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

// magnitude reads a quantity, amount or commission in the schema's number
// format; amounts and commissions may carry the currency symbol.
func (r row) magnitude(key string) (money.Amount, error) {
	s := r.get(key)
	symbol := ""
	if key != "quantity-column" {
		symbol = r.s.symbol
	}
	plain, ok := normalize(s, r.s.numbers, symbol)
	if !ok {
		return money.Amount{}, importer.Flagf("column %q value %q does not match number-format %s", r.s.columns[key], s, r.s.numberFormat())
	}
	a, err := money.ParseAmount(plain)
	if err != nil {
		return money.Amount{}, importer.Flagf("column %q value %q is not a decimal with at most 8 places", r.s.columns[key], s)
	}
	return a, nil
}

func (s *Schema) numberFormat() string {
	if s.numbers == "" {
		return DefaultNumberFormat
	}
	return s.numbers
}

// normalize removes a leading minus sign and, when symbol is set, one
// currency symbol before or after the number, then rewrites the number from
// format into a plain decimal. The default format is passed on unchanged
// for the amount parser to judge, as before decision 0051.
func normalize(s, format, symbol string) (string, bool) {
	s, _ = strings.CutPrefix(s, "-")
	if symbol != "" {
		if rest, ok := strings.CutPrefix(s, symbol); ok {
			s, _ = strings.CutPrefix(trimSpaceOnce(rest, true), "-")
		} else if rest, ok := strings.CutSuffix(s, symbol); ok {
			s = trimSpaceOnce(rest, false)
		}
	}
	if format == "" || format == DefaultNumberFormat {
		return s, true
	}
	f := numberFormats[format]
	if !numberPattern(f.group, f.decimal).MatchString(s) {
		return "", false
	}
	for _, g := range f.group {
		s = strings.ReplaceAll(s, string(g), "")
	}
	return strings.Replace(s, f.decimal, ".", 1), true
}

// trimSpaceOnce removes one space between a symbol and its number.
func trimSpaceOnce(s string, leading bool) string {
	for _, sp := range []string{" ", "\u00a0", "\u202f"} {
		if leading {
			if rest, ok := strings.CutPrefix(s, sp); ok {
				return rest
			}
		} else if rest, ok := strings.CutSuffix(s, sp); ok {
			return rest
		}
	}
	return s
}

// numberPattern matches digits with optional grouping in threes and an
// optional decimal part.
func numberPattern(group, decimal string) *regexp.Regexp {
	whole := `\d+`
	if group != "" {
		g := "[" + regexp.QuoteMeta(group) + "]"
		whole = `(?:\d{1,3}(?:` + g + `\d{3})+|\d+)`
	}
	return regexp.MustCompile(`^` + whole + `(?:` + regexp.QuoteMeta(decimal) + `\d+)?$`)
}

func (r row) date(key string) (date.Date, error) {
	s := r.get(key)
	t, err := time.Parse(r.s.format, s)
	if err != nil {
		return date.Date{}, importer.Flagf("column %q value %q does not match date-format %s", r.s.columns[key], s, r.s.format)
	}
	return date.Parse(t.Format(time.DateOnly))
}

// checkNet flags the row unless the stated net amount is exactly the total
// plus the commission on a buy, or less it on a sell: the check the
// Questrade importer makes (decision 0041 point 4), which catches a net
// column mapped as the total. Nothing is computed from a price.
func (r row) checkNet(action string, amount, commission money.Amount) error {
	if _, ok := r.col["net-amount-column"]; !ok {
		return nil
	}
	net, err := r.magnitude("net-amount-column")
	if err != nil {
		return err
	}
	want, op := amount.Add(commission), "+"
	if action == "sell" {
		want, op = amount.Sub(commission), "-"
	}
	if want.Equal(net) {
		return nil
	}
	total := fmt.Sprintf("%s %s", r.s.columns["amount-column"], r.get("amount-column"))
	if c, ok := r.s.columns["commission-column"]; ok {
		total += fmt.Sprintf(" %s %s %s", op, c, r.get("commission-column"))
	}
	return importer.Flagf("%s is not %s %s: check that %s holds the total before commission",
		total, r.s.columns["net-amount-column"], r.get("net-amount-column"), r.s.columns["amount-column"])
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
	if err := r.checkNet(action, amount, commission); err != nil {
		return err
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
