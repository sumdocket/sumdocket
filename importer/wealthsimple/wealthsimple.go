// Package wealthsimple reads Wealthsimple's activities export (CSV, from
// Activity, "Download activities") into proposed journal events, as
// decision 0042 specifies.
//
// Mappings that rest on vendor notes or open-source importers rather than a
// real export are marked "documented, not verified against a real export"
// and add that note to the rows they map (decision 0040 point 6).
package wealthsimple

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/money"
)

// layout is one of the export's header layouts (decision 0042 point 1).
type layout struct {
	header     []string
	dateColumn string
	unverified string // the source of a layout not seen in real data, or ""
}

var tail = []string{"activity_type", "activity_sub_type"}

func columns(lists ...[]string) []string { return slices.Concat(lists...) }

var layouts = []layout{
	{header: columns([]string{"transaction_date", "settlement_date", "account_id", "account_type"}, tail,
		[]string{"direction", "symbol", "name", "currency", "quantity", "unit_price", "commission", "net_cash_amount"}),
		dateColumn: "transaction_date"},
	{header: columns([]string{"effective_at", "settlement_date", "account_id", "account_type"}, tail,
		[]string{"direction", "symbol", "name", "currency", "quantity", "unit_price", "commission", "net_cash_amount"}),
		dateColumn: "effective_at", unverified: "mycostbase.ca: the effective_at layout"},
	{header: columns([]string{"effective_date", "effective_time", "settlement_date", "account_id", "account_name", "account_type"}, tail,
		[]string{"description", "direction", "symbol", "name", "currency", "quantity", "unit_price", "commission", "net_cash_amount"}),
		dateColumn: "effective_date"},
	{header: columns([]string{"effective_date", "effective_time", "settlement_date", "account_id", "account_type"}, tail,
		[]string{"description", "direction", "symbol", "name", "currency", "quantity", "unit_price", "commission", "net_cash_amount"}),
		dateColumn: "effective_date"},
}

// ftcNote goes with every withholding-tax row (decision 0042).
const ftcNote = "withheld foreign tax may be claimable as a foreign tax credit on your return; Sumdocket does not compute it"

// cashOnly are activity types with no ACB effect when in CAD (decision 0042
// point 4).
var cashOnly = map[string]bool{"MoneyMovement": true, "BonusPayment": true, "AdministrativePayment": true, "Interest": true, "Fee": true}

// Import reads a Wealthsimple export and records every data row on a
// proposal. It returns an error, and proposes nothing, only when the file
// is not an export in a known layout.
func Import(f importer.File, data []byte, m *importer.Map) (*importer.Proposal, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = -1 // a short row is flagged, not fatal; the footer has one field
	head, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("wealthsimple: no header: %w", err)
	}
	var lay *layout
	for i := range layouts {
		if slices.Equal(head, layouts[i].header) {
			lay = &layouts[i]
		}
	}
	if lay == nil {
		return nil, fmt.Errorf("wealthsimple: not a Wealthsimple activities export: header is %q (decision 0042)", head)
	}
	col := map[string]int{}
	for i, name := range lay.header {
		col[name] = i
	}
	p := importer.NewProposal(f)
	type record struct {
		line   int
		fields []string
	}
	var records []record
	for {
		fields, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				return nil, fmt.Errorf("wealthsimple: line %d: %w", pe.StartLine, pe.Err)
			}
			return nil, fmt.Errorf("wealthsimple: %w", err)
		}
		line, _ := r.FieldPos(0) // the record's first line, so a quoted multi-line field keeps later rows right
		records = append(records, record{line, fields})
	}
	if n := len(records); n > 0 && len(records[n-1].fields) == 1 && strings.HasPrefix(records[n-1].fields[0], "As of") {
		records = records[:n-1] // the export footer (decision 0042 point 1)
	}
	var nums []int
	for _, rec := range records {
		row := row{num: rec.line, f: rec.fields, col: col, lay: lay}
		p.Settle(rec.line, row.dispatch(p, m))
		nums = append(nums, rec.line)
	}
	p.MustSettle(nums)
	return p, nil
}

// row is one data record.
type row struct {
	num int
	f   []string
	col map[string]int
	lay *layout
}

// get returns a column's value, or "" when the layout lacks the column.
func (r row) get(name string) string {
	i, ok := r.col[name]
	if !ok {
		return ""
	}
	return strings.TrimSpace(r.f[i])
}

func (r row) amount(name string) (money.Amount, error) {
	s := r.get(name)
	a, err := money.ParseSignedAmount(s)
	if err != nil {
		return money.Amount{}, importer.Flagf("column %q value %q is not a decimal with at most 8 places", name, s)
	}
	return a, nil
}

func (r row) date(name string) (date.Date, error) {
	s := r.get(name)
	if s == "" {
		return date.Date{}, importer.Flagf("column %q is empty", name)
	}
	if len(s) > 10 && (s[10] == 'T' || s[10] == ' ') { // a timestamp: its date part
		s = s[:10]
	}
	d, err := date.Parse(s)
	if err != nil {
		return date.Date{}, importer.Flagf("column %q value %q is not a date (YYYY-MM-DD)", name, r.get(name))
	}
	return d, nil
}

var (
	currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)
	executedAt   = regexp.MustCompile(`\(executed at (\d{4}-\d{2}-\d{2})\)`)
	receivedOn   = regexp.MustCompile(`received on (\d{4}-\d{2}-\d{2})`)
)

// described returns the row's date, replaced by the date that pattern finds
// in the description when there is one, with a note when they differ
// (decision 0042 point 2). The note is added once the row is mapped.
func (r row) described(pattern *regexp.Regexp, phrase, what string) (d date.Date, note string, err error) {
	if d, err = r.date(r.lay.dateColumn); err != nil {
		return
	}
	m := pattern.FindStringSubmatch(r.get("description"))
	if m == nil {
		if _, described := r.col["description"]; described {
			// Never a silent fallback: a one-day difference can change the
			// exchange rate, the order of events or the tax year.
			note = fmt.Sprintf("%s %s is the %s: the description has no %q date (decision 0042)",
				what, d, r.lay.dateColumn, phrase)
		}
		return
	}
	given, err := date.Parse(m[1])
	if err != nil {
		return d, "", importer.Flagf("description date %q is not a real date", m[1])
	}
	if given.Compare(d) != 0 {
		note = fmt.Sprintf("%s %s is the %q date in the description; %s is %s (decision 0042)",
			what, given, phrase, r.lay.dateColumn, d)
	}
	return given, note, nil
}

func (r row) dispatch(p *importer.Proposal, m *importer.Map) error {
	if len(r.f) != len(r.lay.header) {
		return importer.Flagf("row has %d fields, want %d", len(r.f), len(r.lay.header))
	}
	number := r.get("account_id")
	if number == "" {
		return importer.Flagf("column %q is empty", "account_id")
	}
	typ, sub, currency := r.get("activity_type"), r.get("activity_sub_type"), r.get("currency")
	activity := typ
	if sub != "" && sub != "-" {
		activity += "/" + sub
	}
	if m.Registered(number) {
		p.Skip(r.num, "registered account ("+activity+")")
		return nil
	}
	switch {
	case activity == "Trade/BUY" || activity == "Trade/SELL":
		return r.trade(p, m, number, sub == "BUY")
	case typ == "CorporateAction" || typ == "LegacyCorporateAction":
		return importer.Flagf("%s: enter the corporate action by hand as a split, reorganization, elected_transfer or spin_off event (decisions 0042, 0046)", activity)
	case typ == "InternalSecurityTransfer":
		return importer.Flagf("%s: an in-kind transfer moves no cash and needs a hand-written event (decision 0042)", activity)
	case currency == event.CAD && (cashOnly[typ] || typ == "Dividend"):
		p.Skip(r.num, activity)
		return nil
	case currency == event.CAD && activity == "Tax/NRT":
		p.Skip(r.num, "Tax/NRT ("+ftcNote+")")
		return nil
	case typ == "MoneyMovement" && currency != "":
		return importer.Flagf("%s in %s may be a deposit, a withdrawal or a move between your own accounts: enter it by hand (decision 0042)", activity, currency)
	case currency != event.CAD && currencyCode.MatchString(currency) && (typ == "Dividend" || activity == "Tax/NRT"):
		return r.foreignCash(p, m, number, currency, typ == "Dividend", activity)
	}
	in := "in " + currency
	if currency == "" {
		in = "with no currency"
	}
	return importer.Flagf("activity %q %s is not one Sumdocket knows (decision 0042)", activity, in)
}

// trade maps a BUY or SELL (decision 0042 points 2 and 3).
func (r row) trade(p *importer.Proposal, m *importer.Map, number string, buy bool) error {
	trade, dated, err := r.tradeDate()
	if err != nil {
		return err
	}
	settle, err := r.date("settlement_date")
	if err != nil {
		return err
	}
	if err := importer.CheckSettlement(trade, settle); err != nil {
		return err
	}
	qty, err := r.amount("quantity")
	if err != nil {
		return err
	}
	net, err := r.amount("net_cash_amount")
	if err != nil {
		return err
	}
	var commission money.Amount
	if r.get("commission") != "" {
		if commission, err = r.amount("commission"); err != nil {
			return err
		}
	}
	currency := r.get("currency")
	if !currencyCode.MatchString(currency) {
		return importer.Flagf("currency %q is not a three-letter code", currency)
	}
	if commission.Sign() < 0 {
		return importer.Flagf("commission %s is negative", r.get("commission"))
	}
	if qty.IsZero() {
		return importer.Flagf("quantity is zero")
	}
	if buy && (qty.Sign() < 0 || net.Sign() >= 0) || !buy && net.Sign() <= 0 {
		side := "sell"
		if buy {
			side = "buy"
		}
		return importer.Flagf("signs do not fit a %s (quantity %s, net_cash_amount %s)", side, r.get("quantity"), r.get("net_cash_amount"))
	}
	units, _ := money.QuantityOf(qty.Abs()) // Abs is never negative
	account, ok := p.Account(m, r.num, number)
	if !ok {
		return nil
	}
	security, ok := p.Security(m, r.num, r.get("symbol"))
	if !ok {
		return nil
	}
	t := event.Trade{Account: account, Security: security, TradeDate: trade, SettlementDate: settle,
		Quantity: units, Commission: commission, Currency: currency}
	var e event.Event = event.Buy{Trade: t, Cost: net.Abs().Sub(commission)}
	if !buy {
		e = event.Sell{Trade: t, Proceeds: net.Add(commission)}
	}
	if err := p.Propose(e, r.num); err != nil {
		return err
	}
	if dated != "" {
		p.Note(r.num, "%s", dated)
	}
	if !buy {
		// documented, not verified against a real export: no sample has a sell.
		p.Unverified(r.num, "tickerscribe.com and ombg/portfolio-tracker")
	}
	if currency != event.CAD {
		// documented, not verified against a real export: the sample's trades
		// are all in CAD.
		p.Unverified(r.num, "ombg/portfolio-tracker: trades in a foreign currency")
	}
	if r.lay.unverified != "" {
		p.Unverified(r.num, r.lay.unverified)
	}
	return nil
}

// tradeDate returns the trade date: in the latest layout, the "executed at"
// date when the description has one (decision 0042 point 2).
func (r row) tradeDate() (date.Date, string, error) {
	return r.described(executedAt, "executed at", "trade date")
}

// foreignCash maps a foreign-currency dividend (acquired foreign cash, on
// its payment date) or non-resident tax (foreign cash paid out), per
// decisions 0034 and 0042. Documented, not verified against a real export
// (ombg/portfolio-tracker).
func (r row) foreignCash(p *importer.Proposal, m *importer.Map, number, currency string, dividend bool, activity string) error {
	d, dated, err := r.described(receivedOn, "received on", "payment date")
	if err != nil {
		return err
	}
	amount, err := r.amount("net_cash_amount")
	if err != nil {
		return err
	}
	if dividend != (amount.Sign() > 0) {
		return importer.Flagf("%s with net_cash_amount %s has the wrong sign", activity, r.get("net_cash_amount"))
	}
	account, ok := p.Account(m, r.num, number)
	if !ok {
		return nil
	}
	note := r.get("description")
	if note == "" {
		note = strings.TrimSpace(activity + " " + r.get("symbol"))
	}
	cash := event.ForeignCash{Account: account, Date: d, Currency: currency, Amount: amount.Abs(), Note: note}
	var e event.Event = event.ForeignCashReceipt{ForeignCash: cash}
	if !dividend {
		e = event.ForeignCashPayment{ForeignCash: cash}
	}
	if err := p.Propose(e, r.num); err != nil {
		return err
	}
	if dated != "" {
		p.Note(r.num, "%s", dated)
	}
	if !dividend {
		p.Note(r.num, "a payment out of the %s cash pool: the matching Dividend row is taken as the gross amount, "+
			"before this tax (decision 0042); %s", currency, ftcNote)
	}
	p.Unverified(r.num, "ombg/portfolio-tracker")
	return nil
}
