// Package questrade reads Questrade's account activity export (the .xlsx
// file from Reports, "Export to Excel") into proposed journal events, as
// decision 0041 specifies.
//
// Mappings that rest on open-source importers rather than a real export are
// marked "documented, not verified against a real export" and add that note
// to the rows they map (decision 0040 point 6).
package questrade

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/importer/xlsx"
	"github.com/sumdocket/sumdocket/money"
)

// The export's columns, in order (decision 0041 point 1).
const (
	colTransactionDate = iota
	colSettlementDate
	colAction
	colSymbol
	colDescription
	colQuantity
	colPrice
	colGross
	colCommission
	colNet
	colCurrency
	colAccount
	colActivityType
	colAccountType
	numColumns
)

var header = []string{
	"Transaction Date", "Settlement Date", "Action", "Symbol", "Description", "Quantity", "Price",
	"Gross Amount", "Commission", "Net Amount", "Currency", "Account #", "Activity Type", "Account Type",
}

// skips are actions with no ACB effect (decision 0041 point 5), with the
// code the report counts them under.
var skips = map[string]string{
	"NAC": "NAC (name change; may need a ticker_change event, or a reorganization if the security itself changed; decisions 0006, 0046)",
	"BRW": "BRW (journal between account sides; may need a foreign_cash_transfer, decision 0034)",
}

func init() {
	for _, a := range []string{"CON", "DEP", "EFT", "WDR", "INT", "LFJ", "FCH", "HST", "TFI", "TF6", "TFO", "MGR", "ADJ", "GRT", "EGT"} {
		skips[a] = a
	}
}

// Import reads a Questrade export and records every data row on a proposal.
// It returns an error, and proposes nothing, only when the file is not an
// export in the expected layout.
func Import(f importer.File, data []byte, m *importer.Map) (*importer.Proposal, error) {
	rows, err := xlsx.Read(data)
	if err != nil {
		return nil, fmt.Errorf("questrade: %w", err)
	}
	if len(rows) == 0 {
		return nil, errors.New("questrade: the worksheet is empty")
	}
	if err := checkHeader(rows[0]); err != nil {
		return nil, err
	}
	imp := importer.NewProposal(f)
	r := run{p: imp, m: m}
	var nums []int
	for _, row := range rows[1:] {
		r.row(row)
		nums = append(nums, row.Num)
	}
	r.flushFXT()
	imp.MustSettle(nums)
	return imp, nil
}

func checkHeader(row xlsx.Row) error {
	got := make([]string, min(row.Width(), numColumns+1)) // one extra shows a column too many
	for i := range got {
		got[i] = row.Cell(i).Text
	}
	if !slices.Equal(got, header) {
		return fmt.Errorf("questrade: not a Questrade activity export: header is %q, want %q (decision 0041)", got, header)
	}
	return nil
}

// run holds the state of one import: an FXT row waiting for its pair.
type run struct {
	p       *importer.Proposal
	m       *importer.Map
	pending *fxtLeg
}

// fxtLeg is one row of a currency conversion.
type fxtLeg struct {
	row      int
	account  string
	date     date.Date
	currency string
	net      money.Amount
}

// cells reads one row's cells by column, with stored-text checks.
type cells struct {
	row xlsx.Row
}

func (c cells) raw(col int) xlsx.Cell { return c.row.Cell(col) }

// text returns a column's stored text. Amounts, quantities and dates must
// be text cells: a numeric cell is a binary double, which is never
// converted (decision 0041 point 2).
func (c cells) text(col int) (string, error) {
	cell := c.raw(col)
	if cell.Kind == xlsx.Number {
		return "", importer.Flagf("column %q holds a number cell, not text; only stored text is read (decision 0041)", header[col])
	}
	return strings.TrimSpace(cell.Text), nil
}

func (c cells) signed(col int) (money.Amount, error) {
	s, err := c.text(col)
	if err != nil {
		return money.Amount{}, err
	}
	a, err := money.ParseSignedAmount(s)
	if err != nil {
		return money.Amount{}, importer.Flagf("column %q value %q is not a decimal with at most 8 places", header[col], s)
	}
	return a, nil
}

func (c cells) date(col int) (date.Date, error) {
	s, err := c.text(col)
	if err != nil {
		return date.Date{}, err
	}
	if len(s) > 10 && s[10] == ' ' { // "2025-01-03 12:00:00 AM"
		s = s[:10]
	}
	d, err := date.Parse(s)
	if err != nil {
		return date.Date{}, importer.Flagf("column %q value %q is not a date (YYYY-MM-DD)", header[col], c.raw(col).Text)
	}
	return d, nil
}

// account returns the broker account number. It may be an integer numeric
// cell (decision 0041 point 2).
func (c cells) account() (string, error) {
	cell := c.raw(colAccount)
	s := strings.TrimSpace(cell.Text)
	if s == "" {
		return "", importer.Flagf("column %q is empty", header[colAccount])
	}
	if cell.Kind == xlsx.Number && strings.ContainsAny(s, ".eE-") {
		return "", importer.Flagf("column %q holds the number %s, not an account number", header[colAccount], s)
	}
	return s, nil
}

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

func (c cells) currency() (string, error) {
	s, err := c.text(colCurrency)
	if err != nil {
		return "", err
	}
	if !currencyCode.MatchString(s) {
		return "", importer.Flagf("currency %q is not a three-letter code", s)
	}
	return s, nil
}

// textColumns must be text cells on every row, whether or not a mapping
// reads them: a number cell is a binary double, never converted (decision
// 0041 point 2).
var textColumns = []int{colTransactionDate, colSettlementDate, colQuantity, colPrice, colGross, colCommission, colNet}

func (r *run) row(row xlsx.Row) {
	c := cells{row}
	for _, col := range textColumns {
		if _, err := c.text(col); err != nil {
			r.flushFXT()
			r.p.Settle(row.Num, err)
			return
		}
	}
	action := strings.ToUpper(strings.TrimSpace(c.raw(colAction).Text))
	if action != "FXT" {
		r.flushFXT()
	}
	r.p.Settle(row.Num, r.dispatch(row.Num, c, action))
}

// dispatch maps one row, or returns the reason to flag it. A row skipped
// or settled by account resolution returns nil.
func (r *run) dispatch(num int, c cells, action string) error {
	number, err := c.account()
	if err != nil {
		return err
	}
	if r.m.Registered(number) {
		shown := action
		if shown == "" {
			shown = "blank action"
		}
		r.p.Skip(num, "registered account ("+shown+")")
		return nil
	}
	activity := strings.TrimSpace(c.raw(colActivityType).Text)
	description := strings.TrimSpace(c.raw(colDescription).Text)
	if code, ok := skips[action]; ok {
		r.p.Skip(num, code)
		return nil
	}
	switch {
	case action == "BUY" || action == "SELL":
		return r.trade(num, c, number, action)
	case action == "DIV" || action == "" && activity == "Dividends":
		return r.dividend(num, c, number, action, description)
	case action == "":
		return importer.Flagf("blank action with Activity Type %q is not a known combination (decision 0041)", activity)
	case action == "FXT":
		return r.fxt(num, c, number)
	case action == "REI":
		return r.reinvestment(num, c, number)
	case action == "DIS" && strings.Contains(description, "STK SPLIT"):
		return importer.Flagf("DIS described as a stock split: enter it as a split event (decision 0041)")
	case action == "DIS":
		return importer.Flagf("DIS (stock distribution) may be a split, a stock dividend or a spin-off: enter a split, spin_off or reorganization event by hand (decisions 0041, 0046)")
	case action == "CIL":
		return importer.Flagf("CIL (cash in lieu) belongs with its split: enter a fractional_cash event with that split (decisions 0021, 0041)")
	case action == "LIQ" || action == "RDM" || action == "RED":
		return importer.Flagf("%s (redemption) may be a sale or a wind-up: enter it by hand (decision 0041)", action)
	}
	return importer.Flagf("action %q is not one Sumdocket knows (decision 0041)", c.raw(colAction).Text)
}

// tradeDates returns the trade and settlement dates, checking the gap
// between them (decision 0041 point 3).
func tradeDates(c cells) (trade, settle date.Date, err error) {
	if trade, err = c.date(colTransactionDate); err != nil {
		return
	}
	if settle, err = c.date(colSettlementDate); err != nil {
		return
	}
	err = importer.CheckSettlement(trade, settle)
	return
}

// trade maps a BUY or SELL (decision 0041 points 4 and 5; verified against
// an export-derived sample).
func (r *run) trade(num int, c cells, number, action string) error {
	trade, settle, err := tradeDates(c)
	if err != nil {
		return err
	}
	qty, err := c.signed(colQuantity)
	if err != nil {
		return err
	}
	gross, err := c.signed(colGross)
	if err != nil {
		return err
	}
	commission, err := c.signed(colCommission)
	if err != nil {
		return err
	}
	net, err := c.signed(colNet)
	if err != nil {
		return err
	}
	currency, err := c.currency()
	if err != nil {
		return err
	}
	if qty.IsZero() {
		return importer.Flagf("quantity is zero")
	}
	if !gross.Add(commission).Equal(net) {
		return importer.Flagf("Gross Amount %s + Commission %s is not Net Amount %s",
			c.raw(colGross).Text, c.raw(colCommission).Text, c.raw(colNet).Text)
	}
	buy := action == "BUY"
	if buy != (qty.Sign() > 0) || buy && gross.Sign() > 0 || !buy && gross.Sign() < 0 || commission.Sign() > 0 {
		return importer.Flagf("signs do not fit a %s (quantity %s, gross %s, commission %s)", strings.ToLower(action),
			c.raw(colQuantity).Text, c.raw(colGross).Text, c.raw(colCommission).Text)
	}
	units, _ := money.QuantityOf(qty.Abs()) // Abs is never negative
	account, ok := r.p.Account(r.m, num, number)
	if !ok {
		return nil
	}
	security, ok := r.p.Security(r.m, num, strings.TrimSpace(c.raw(colSymbol).Text))
	if !ok {
		return nil
	}
	t := event.Trade{Account: account, Security: security, TradeDate: trade, SettlementDate: settle,
		Quantity: units, Commission: commission.Abs(), Currency: currency}
	var e event.Event = event.Sell{Trade: t, Proceeds: gross.Abs()}
	if buy {
		e = event.Buy{Trade: t, Cost: gross.Abs()}
	}
	return r.p.Propose(e, num)
}

// dividend maps a cash dividend or distribution: no ACB effect, but foreign
// currency received is acquired foreign cash, dated on the payment date
// (decisions 0033, 0034, 0041).
func (r *run) dividend(num int, c cells, number, action, description string) error {
	net, err := c.signed(colNet)
	if err != nil {
		return err
	}
	currency, err := c.currency()
	if err != nil {
		return err
	}
	if net.Sign() < 0 {
		return importer.Flagf("negative dividend row (tax withheld): enter any foreign cash payment by hand (decision 0041)")
	}
	if currency == event.CAD || net.IsZero() {
		code := "DIV"
		if action == "" {
			code = "Dividends (blank action)"
		}
		r.p.Skip(num, code)
		return nil
	}
	paid, err := c.date(colTransactionDate) // the payment date in the sample
	if err != nil {
		return err
	}
	account, ok := r.p.Account(r.m, num, number)
	if !ok {
		return nil
	}
	e := event.ForeignCashReceipt{ForeignCash: event.ForeignCash{Account: account, Date: paid, Currency: currency,
		Amount: net, Note: description}}
	if err := r.p.Propose(e, num); err != nil {
		return err
	}
	if action == "" {
		r.p.Note(num, "blank action read as a dividend from Activity Type \"Dividends\" (decision 0041)")
		// documented, not verified against a real export: the sample has
		// blank-action rows only in CAD.
		r.p.Unverified(num, "ombg/portfolio-tracker's Questrade parser")
	}
	return nil
}

// fxt holds a conversion row until its other half arrives: the next row,
// same account and date, another currency, opposite sign (decision 0041).
// Documented, not verified against a real export (tsiemens/acb).
func (r *run) fxt(num int, c cells, number string) error {
	d, err := c.date(colTransactionDate)
	if err != nil {
		r.flushFXT()
		return err
	}
	net, err := c.signed(colNet)
	if err != nil {
		r.flushFXT()
		return err
	}
	currency, err := c.currency()
	if err != nil {
		r.flushFXT()
		return err
	}
	leg := &fxtLeg{row: num, account: number, date: d, currency: currency, net: net}
	first := r.pending
	if first == nil || first.account != number || first.date.Compare(d) != 0 || first.currency == currency ||
		first.net.Sign()*net.Sign() != -1 {
		r.flushFXT()
		r.pending = leg
		return nil
	}
	r.pending = nil
	from, to := first, leg
	if from.net.Sign() > 0 {
		from, to = to, from
	}
	account, ok := r.p.Account(r.m, first.row, number)
	if !ok {
		r.p.Flag(num, "FXT row pairs with row %d, which could not be mapped", first.row)
		return nil
	}
	e := event.FXConversion{Account: account, Date: d, FromCurrency: from.currency, FromAmount: from.net.Abs(),
		ToCurrency: to.currency, ToAmount: to.net}
	if err := event.Check(e); err != nil {
		r.p.Flag(first.row, "%v", err)
		return importer.Flagf("%v", err)
	}
	r.p.Map(e, first.row, num)
	r.p.Unverified(first.row, "tsiemens/acb")
	return nil
}

// flushFXT flags a conversion row left without its other half.
func (r *run) flushFXT() {
	if r.pending != nil {
		r.p.Flag(r.pending.row, "FXT row has no matching row for the other currency on the same day and account")
		r.pending = nil
	}
}

// reinvestment maps a REI row to a buy with commission 0 and the reinvested
// net amount as cost, always with a review note (decisions 0020, 0041).
// Documented, not verified against a real export (tsiemens/acb).
func (r *run) reinvestment(num int, c cells, number string) error {
	trade, settle, err := tradeDates(c)
	if err != nil {
		return err
	}
	qty, err := c.signed(colQuantity)
	if err != nil {
		return err
	}
	net, err := c.signed(colNet)
	if err != nil {
		return err
	}
	currency, err := c.currency()
	if err != nil {
		return err
	}
	if qty.Sign() <= 0 || net.Sign() >= 0 {
		return importer.Flagf("signs do not fit a reinvestment (quantity %s, net %s)", c.raw(colQuantity).Text, c.raw(colNet).Text)
	}
	units, _ := money.QuantityOf(qty)
	account, ok := r.p.Account(r.m, num, number)
	if !ok {
		return nil
	}
	security, ok := r.p.Security(r.m, num, strings.TrimSpace(c.raw(colSymbol).Text))
	if !ok {
		return nil
	}
	e := event.Buy{Trade: event.Trade{Account: account, Security: security, TradeDate: trade, SettlementDate: settle,
		Quantity: units, Currency: currency}, Cost: net.Abs()}
	if err := r.p.Propose(e, num); err != nil {
		return err
	}
	r.p.Note(num, "REI read as a dividend reinvestment (a buy); if it was a trust's reinvested distribution, "+
		"replace it with a reinvested_distribution event (decision 0020)")
	r.p.Unverified(num, "tsiemens/acb")
	return nil
}
