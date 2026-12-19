// Package event defines the v0.1-core journal events and their validation.
//
// Events are immutable value types. Validate checks one event on its own;
// checks that need other events (references, ordering, pool state) belong to
// the journal and the engine. Presence of required input keys is enforced by
// the event-file parser; Validate enforces everything that can be checked on
// the decoded value.
//
// Anything outside v0.1 is rejected with E.SCOPE.UNSUPPORTED_EVENT
// (decision 0001). Amounts may be in any ISO 4217-style currency code;
// foreign amounts are translated by the engine (05 rule 11).
package event

import (
	"regexp"
	"strings"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/money"
)

// Kind names an event type. It is also the "kind" key in the event file.
type Kind string

// Event kinds.
const (
	KindDefineTaxpayer                  Kind = "define_taxpayer"
	KindDefineAccount                   Kind = "define_account"
	KindDefineSecurity                  Kind = "define_security"
	KindTickerChange                    Kind = "ticker_change"
	KindClassify                        Kind = "classify"
	KindBuy                             Kind = "buy"
	KindSell                            Kind = "sell"
	KindRegisteredRepurchaseDeclaration Kind = "registered_repurchase_declaration"
	KindReversal                        Kind = "reversal"
	KindReturnOfCapital                 Kind = "return_of_capital"
	KindReinvestedDistribution          Kind = "reinvested_distribution"
	KindSplit                           Kind = "split"
	KindFractionalCash                  Kind = "fractional_cash"
	KindOpeningPool                     Kind = "opening_pool"
	KindOpeningLossBalance              Kind = "opening_loss_balance"
	KindFXConversion                    Kind = "fx_conversion"
	KindForeignCashReceipt              Kind = "foreign_cash_receipt"
	KindForeignCashPayment              Kind = "foreign_cash_payment"
	KindForeignCashTransfer             Kind = "foreign_cash_transfer"
	KindOpeningForeignCash              Kind = "opening_foreign_cash"
	KindT3Slip                          Kind = "t3_slip"
	KindReorganization                  Kind = "reorganization"
	KindElectedTransfer                 Kind = "elected_transfer"
	KindSpinOff                         Kind = "spin_off"
	KindSpinOffElection                 Kind = "spin_off_election"
	KindRolloverElectionOut             Kind = "rollover_election_out"
)

// Event kinds for explicit missing-only historical tax facts.
const (
	KindAttestAccountLocation Kind = "attest_account_location"
	KindAttestSecuritySFP     Kind = "attest_security_sfp"
)

var kinds = []Kind{
	KindDefineTaxpayer, KindDefineAccount, KindDefineSecurity, KindTickerChange,
	KindClassify, KindBuy, KindSell, KindRegisteredRepurchaseDeclaration, KindReversal,
	KindReturnOfCapital, KindReinvestedDistribution, KindSplit, KindFractionalCash,
	KindOpeningPool, KindOpeningLossBalance, KindFXConversion, KindForeignCashReceipt,
	KindForeignCashPayment, KindForeignCashTransfer, KindOpeningForeignCash, KindT3Slip,
	KindReorganization, KindElectedTransfer, KindSpinOff, KindSpinOffElection, KindRolloverElectionOut,
	KindAttestAccountLocation, KindAttestSecuritySFP,
}

// Kinds returns the supported event kinds in canonical order.
func Kinds() []Kind { return append([]Kind(nil), kinds...) }

// Event is a journal event.
type Event interface {
	Kind() Kind
	Validate() error
	// Origin returns where an imported event came from; the zero Source
	// for a hand-written event.
	Origin() Source
}

// Check validates e on its own, including its Source.
func Check(e Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	return e.Origin().validate()
}

// Source records where an imported event came from: the import file's base
// name, the SHA-256 of its bytes, and the 1-based row, the header being row
// 1 (decision 0040). It is part of the event, so it enters the journal and
// its hash chain, but no calculation reads it.
type Source struct {
	File   string
	SHA256 string
	Row    int
}

// IsZero reports whether s is absent (a hand-written event).
func (s Source) IsZero() bool { return s == Source{} }

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (s Source) validate() error {
	switch {
	case s.IsZero():
		return nil
	case s.File == "" || strings.ContainsAny(s.File, `/\`):
		return cite.ErrInvalidEvent.Newf("source file %q must be a file's base name", s.File)
	case !sha256Hex.MatchString(s.SHA256):
		return cite.ErrInvalidEvent.New("source sha256 must be 64 lowercase hex digits")
	case s.Row < 1:
		return cite.ErrInvalidEvent.Newf("source row %d must be 1 or more", s.Row)
	}
	return nil
}

// Sourced is embedded in every event kind to carry its optional Source.
type Sourced struct {
	Source Source
}

// Origin implements Event.
func (s Sourced) Origin() Source { return s.Source }

// WithSource returns a copy of e carrying source s. It panics on a type
// outside this package's kinds, which only a programming error can pass.
func WithSource(e Event, s Source) Event {
	switch e := e.(type) {
	case AttestAccountLocation:
		e.Source = s
		return e
	case AttestSecuritySFP:
		e.Source = s
		return e
	case DefineTaxpayer:
		e.Source = s
		return e
	case DefineAccount:
		e.Source = s
		return e
	case DefineSecurity:
		e.Source = s
		return e
	case TickerChange:
		e.Source = s
		return e
	case Classify:
		e.Source = s
		return e
	case Buy:
		e.Source = s
		return e
	case Sell:
		e.Source = s
		return e
	case RegisteredRepurchaseDeclaration:
		e.Source = s
		return e
	case Reversal:
		e.Source = s
		return e
	case ReturnOfCapital:
		e.Source = s
		return e
	case ReinvestedDistribution:
		e.Source = s
		return e
	case Split:
		e.Source = s
		return e
	case FractionalCash:
		e.Source = s
		return e
	case OpeningPool:
		e.Source = s
		return e
	case OpeningLossBalance:
		e.Source = s
		return e
	case FXConversion:
		e.Source = s
		return e
	case ForeignCashReceipt:
		e.Source = s
		return e
	case ForeignCashPayment:
		e.Source = s
		return e
	case ForeignCashTransfer:
		e.Source = s
		return e
	case OpeningForeignCash:
		e.Source = s
		return e
	case T3Slip:
		e.Source = s
		return e
	case Reorganization:
		e.Source = s
		return e
	case ElectedTransfer:
		e.Source = s
		return e
	case SpinOff:
		e.Source = s
		return e
	case SpinOffElection:
		e.Source = s
		return e
	case RolloverElectionOut:
		e.Source = s
		return e
	default:
		panic("event.WithSource: unknown event type " + string(e.Kind()))
	}
}

// Identifiers are user-chosen and opaque to the engine.
type (
	// TaxpayerID identifies an individual taxpayer.
	TaxpayerID string
	// AccountID identifies a brokerage account.
	AccountID string
	// SecurityID identifies a security by its material attributes, not its
	// ticker (decision 0006).
	SecurityID string
	// Seq is a journal sequence number, assigned by the journal on append.
	Seq int64
)

var idPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// CheckID checks a user-chosen identifier, naming it field in the error.
func CheckID(field, id string) error { return checkID(field, id) }

func checkID(field, id string) error {
	if id == "" {
		return cite.ErrInvalidEvent.Newf("%s is required", field)
	}
	if !idPattern.MatchString(id) {
		return cite.ErrInvalidEvent.Newf("%s %q must match %s", field, id, idPattern)
	}
	return nil
}

func checkDate(field string, d date.Date) error {
	if d.IsZero() {
		return cite.ErrInvalidEvent.Newf("%s is required", field)
	}
	return nil
}

// CAD is the Canadian dollar, the currency every result is computed in
// (05 rule 11).
const CAD = "CAD"

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// checkCurrency requires a three-letter uppercase currency code, as in the
// Bank of Canada's FX<CCC>CAD series names.
func checkCurrency(c string) error {
	if c == "" {
		return cite.ErrInvalidEvent.New("currency is required")
	}
	if !currencyCode.MatchString(c) {
		return cite.ErrInvalidEvent.Newf("currency %q must be a three-letter uppercase code such as CAD or USD", c)
	}
	return nil
}

// checkForeign requires a currency other than CAD: the foreign cash events
// track foreign currency as property (05 rule 11).
func checkForeign(c string) error {
	if err := checkCurrency(c); err != nil {
		return err
	}
	if c == CAD {
		return cite.ErrInvalidEvent.New("currency must be a foreign currency, not CAD: Canadian dollars are not tracked as property")
	}
	return nil
}

func checkPositive(field string, a money.Amount) error {
	if a.Sign() <= 0 {
		return cite.ErrInvalidEvent.Newf("%s must be greater than zero", field)
	}
	return nil
}

// checkPaymentDate requires a payment date on a foreign-currency
// distribution, whose exchange rate is taken on that date (decision 0033),
// and refuses one before the record date.
func checkPaymentDate(currency string, record, payment date.Date) error {
	if payment.IsZero() {
		if currency != CAD {
			return cite.ErrInvalidEvent.Newf("payment_date is required for a %s distribution: its exchange rate is taken on the payment date (decision 0033)", currency)
		}
		return nil
	}
	if payment.Before(record) {
		return cite.ErrInvalidEvent.Newf("payment_date %s is before record_date %s", payment, record)
	}
	return nil
}

// Classification is the user's capital/business classification (05 rule 1;
// decision 0005).
type Classification string

const (
	// Capital means dealings on capital account; included in the capital
	// ledger.
	Capital Classification = "capital"
	// Business means business or trading income; excluded from the capital
	// ledger.
	Business Classification = "business"
)

func (c Classification) valid() bool { return c == Capital || c == Business }

// AccountType is the tax character of an account.
type AccountType string

// AccountTaxable is the only account type in v0.1-core.
const AccountTaxable AccountType = "taxable"

// Registered account types are recognised so they can be refused by name.
var registeredTypes = map[AccountType]bool{"tfsa": true, "rrsp": true, "rrif": true}

// AccountLocation says whether an account is held in Canada or outside it,
// as the user attests. Everything held in a foreign account counts toward
// the T1135 cost amount (decision 0030). Empty means not stated.
type AccountLocation string

// Account locations.
const (
	InCanada      AccountLocation = "canada"
	OutsideCanada AccountLocation = "foreign"
)

// DefineTaxpayer declares a taxpayer. SpouseOf optionally declares this
// taxpayer the spouse or common-law partner of another (decision 0002).
type DefineTaxpayer struct {
	ID       TaxpayerID
	SpouseOf TaxpayerID
	Sourced
}

// Kind implements Event.
func (DefineTaxpayer) Kind() Kind { return KindDefineTaxpayer }

// Validate implements Event.
func (e DefineTaxpayer) Validate() error {
	if err := checkID("taxpayer id", string(e.ID)); err != nil {
		return err
	}
	if e.SpouseOf != "" {
		if err := checkID("spouse_of", string(e.SpouseOf)); err != nil {
			return err
		}
		if e.SpouseOf == e.ID {
			return cite.ErrInvalidEvent.Newf("taxpayer %s cannot be their own spouse", e.ID)
		}
	}
	return nil
}

// DefineAccount declares an account owned by a taxpayer.
type DefineAccount struct {
	ID       AccountID
	Taxpayer TaxpayerID
	Type     AccountType
	Location AccountLocation // optional
	Sourced
}

// Kind implements Event.
func (DefineAccount) Kind() Kind { return KindDefineAccount }

// Validate implements Event.
func (e DefineAccount) Validate() error {
	if err := checkID("account id", string(e.ID)); err != nil {
		return err
	}
	if err := checkID("taxpayer", string(e.Taxpayer)); err != nil {
		return err
	}
	if e.Location != "" && e.Location != InCanada && e.Location != OutsideCanada {
		return cite.ErrInvalidEvent.Newf("location %q must be %q or %q", e.Location, InCanada, OutsideCanada)
	}
	switch {
	case e.Type == "":
		return cite.ErrInvalidEvent.New("account type is required")
	case e.Type == AccountTaxable:
		return nil
	case registeredTypes[e.Type]:
		return cite.ErrUnsupportedEvent.Newf("registered account type %q is not in v0.1-core (registered tracking is v0.3)", e.Type)
	default:
		return cite.ErrInvalidEvent.Newf("unknown account type %q", e.Type)
	}
}

// DefineSecurity declares a security by its material attributes
// (decision 0006). Ticker is a display label only. SpecifiedForeignProperty
// is the user's attestation that the security is specified foreign property
// wherever it is held, for example a non-resident corporation's shares
// (decision 0030); nil means not stated.
type DefineSecurity struct {
	ID                       SecurityID
	Issuer                   string
	Class                    string
	Ticker                   string
	Currency                 string
	SpecifiedForeignProperty *bool
	Sourced
}

// Kind implements Event.
func (DefineSecurity) Kind() Kind { return KindDefineSecurity }

// Validate implements Event.
func (e DefineSecurity) Validate() error {
	if err := checkID("security id", string(e.ID)); err != nil {
		return err
	}
	if e.Issuer == "" {
		return cite.ErrInvalidEvent.New("issuer is required (material attribute)")
	}
	if e.Class == "" {
		return cite.ErrInvalidEvent.New("class/series is required (material attribute)")
	}
	return checkCurrency(e.Currency)
}

// TickerChange changes a security's display ticker; identity and pool are
// unchanged (decision 0006).
type TickerChange struct {
	Security  SecurityID
	Date      date.Date
	NewTicker string
	Sourced
}

// Kind implements Event.
func (TickerChange) Kind() Kind { return KindTickerChange }

// Validate implements Event.
func (e TickerChange) Validate() error {
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if err := checkDate("date", e.Date); err != nil {
		return err
	}
	if e.NewTicker == "" {
		return cite.ErrInvalidEvent.New("new_ticker is required")
	}
	return nil
}

// Classify sets the capital/business classification of a security
// (decision 0005).
type Classify struct {
	Security       SecurityID
	Classification Classification
	Sourced
}

// Kind implements Event.
func (Classify) Kind() Kind { return KindClassify }

// Validate implements Event.
func (e Classify) Validate() error {
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if !e.Classification.valid() {
		return cite.ErrInvalidEvent.Newf("classification %q must be %q or %q", e.Classification, Capital, Business)
	}
	return nil
}

// Trade holds the fields Buy and Sell share.
type Trade struct {
	Account        AccountID
	Security       SecurityID
	TradeDate      date.Date // drives the calculation (decision 0007)
	SettlementDate date.Date // stored, not used in v0.1-core
	Quantity       money.Quantity
	Commission     money.Amount // see Buy and Sell
	Currency       string
	// Classification optionally overrides the security's classification for
	// this event only (decision 0005).
	Classification Classification
}

func (t Trade) validate() error {
	if err := checkID("account", string(t.Account)); err != nil {
		return err
	}
	if err := checkID("security", string(t.Security)); err != nil {
		return err
	}
	if err := checkDate("trade_date", t.TradeDate); err != nil {
		return err
	}
	if err := checkDate("settlement_date", t.SettlementDate); err != nil {
		return err
	}
	if t.SettlementDate.Before(t.TradeDate) {
		return cite.ErrInvalidEvent.Newf("settlement_date %s is before trade_date %s", t.SettlementDate, t.TradeDate)
	}
	if t.Quantity.IsZero() {
		return cite.ErrInvalidEvent.New("quantity must be greater than zero")
	}
	if t.Classification != "" && !t.Classification.valid() {
		return cite.ErrInvalidEvent.Newf("classification override %q must be %q or %q", t.Classification, Capital, Business)
	}
	return checkCurrency(t.Currency)
}

// Buy is an acquisition. Cost is the total consideration paid, excluding
// Commission; Commission is an acquisition expense added to ACB
// (decision 0011).
type Buy struct {
	Trade
	Cost money.Amount
	Sourced
}

// Kind implements Event.
func (Buy) Kind() Kind { return KindBuy }

// Validate implements Event.
func (e Buy) Validate() error { return e.validate() }

// Sell is a disposition. Proceeds is the total consideration received,
// before Commission; Commission is an expense of disposition (decision 0011).
type Sell struct {
	Trade
	Proceeds money.Amount
	Sourced
}

// Kind implements Event.
func (Sell) Kind() Kind { return KindSell }

// Validate implements Event.
func (e Sell) Validate() error { return e.validate() }

// RegisteredRepurchaseDeclaration records, for the loss sale at journal
// sequence Sale, the quantity of identical property acquired in a registered
// plan in the superficial-loss window and held at its end. Zero is an
// explicit "no" (decision 0009).
type RegisteredRepurchaseDeclaration struct {
	Sale     Seq
	Quantity money.Quantity
	Sourced
}

// Kind implements Event.
func (RegisteredRepurchaseDeclaration) Kind() Kind { return KindRegisteredRepurchaseDeclaration }

// Validate implements Event.
func (e RegisteredRepurchaseDeclaration) Validate() error {
	if e.Sale <= 0 {
		return cite.ErrInvalidEvent.New("sale (journal sequence of the loss sale) is required")
	}
	return nil
}

// Reversal voids the event at journal sequence Target (decision 0014).
type Reversal struct {
	Target Seq
	Sourced
}

// Kind implements Event.
func (Reversal) Kind() Kind { return KindReversal }

// Validate implements Event.
func (e Reversal) Validate() error {
	if e.Target <= 0 {
		return cite.ErrInvalidEvent.New("target (journal sequence to reverse) is required")
	}
	return nil
}

// ReturnOfCapital is a return of capital (T3 box 42) on a security, entered
// per unit; the engine multiplies it by the units each taxpayer holds on the
// record date (decision 0020). A negative PerUnit is a negative box 42,
// which increases ACB (05 rule 6). A foreign-currency return of capital is
// translated on its PaymentDate, which it must then carry (decision 0033).
type ReturnOfCapital struct {
	Security    SecurityID
	RecordDate  date.Date
	PerUnit     money.Amount
	Currency    string
	PaymentDate date.Date
	Sourced
}

// Kind implements Event.
func (ReturnOfCapital) Kind() Kind { return KindReturnOfCapital }

// Validate implements Event.
func (e ReturnOfCapital) Validate() error {
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if err := checkDate("record_date", e.RecordDate); err != nil {
		return err
	}
	if e.PerUnit.IsZero() {
		return cite.ErrInvalidEvent.New("per_unit must not be zero")
	}
	if err := checkCurrency(e.Currency); err != nil {
		return err
	}
	return checkPaymentDate(e.Currency, e.RecordDate, e.PaymentDate)
}

// ReinvestedDistribution is one distribution reinvested in units in one
// account: Units issued for Amount reinvested (decision 0020). It adds actual
// cost and units to the pool and is a rule 4 acquisition (05 rule 7). A
// foreign-currency one is translated on its PaymentDate (decision 0033).
type ReinvestedDistribution struct {
	Account     AccountID
	Security    SecurityID
	RecordDate  date.Date
	Units       money.Quantity
	Amount      money.Amount
	Currency    string
	PaymentDate date.Date
	Sourced
}

// Kind implements Event.
func (ReinvestedDistribution) Kind() Kind { return KindReinvestedDistribution }

// Validate implements Event.
func (e ReinvestedDistribution) Validate() error {
	if err := checkID("account", string(e.Account)); err != nil {
		return err
	}
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if err := checkDate("record_date", e.RecordDate); err != nil {
		return err
	}
	if e.Units.IsZero() {
		return cite.ErrInvalidEvent.New("units must be greater than zero")
	}
	if err := checkCurrency(e.Currency); err != nil {
		return err
	}
	return checkPaymentDate(e.Currency, e.RecordDate, e.PaymentDate)
}

// Split is a stock split or consolidation of a security, effective on Date:
// every Old units become New units (2:1 split: New 2, Old 1; 1:5
// consolidation: New 1, Old 5). Total ACB is unchanged (05 rule 8). The
// event asserts the IT-65 conditions: same class, proportional replacement,
// unchanged rights.
type Split struct {
	Security SecurityID
	Date     date.Date
	New      money.Quantity
	Old      money.Quantity
	Sourced
}

// Kind implements Event.
func (Split) Kind() Kind { return KindSplit }

// Validate implements Event.
func (e Split) Validate() error {
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if err := checkDate("date", e.Date); err != nil {
		return err
	}
	if e.New.IsZero() || e.Old.IsZero() {
		return cite.ErrInvalidEvent.New("new and old must both be greater than zero")
	}
	if e.New.Cmp(e.Old) == 0 {
		return cite.ErrInvalidEvent.New("a split must change the number of units")
	}
	return nil
}

// FractionalCash is cash received in lieu of a fractional unit. It disposes
// of exactly the non-whole part of the account owner's pool (decision 0021).
type FractionalCash struct {
	Account  AccountID
	Security SecurityID
	Date     date.Date
	Proceeds money.Amount
	Currency string
	Sourced
}

// Kind implements Event.
func (FractionalCash) Kind() Kind { return KindFractionalCash }

// Validate implements Event.
func (e FractionalCash) Validate() error {
	if err := checkID("account", string(e.Account)); err != nil {
		return err
	}
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if err := checkDate("date", e.Date); err != nil {
		return err
	}
	return checkCurrency(e.Currency)
}

// OpeningPool is a position held before the journal starts: Units and ACB
// as of Date, with an Attestation saying where the ACB comes from
// (decision 0022; 05 rule 2 forbids unverified broker book value). Account
// optionally says where the units are held, which the T1135 flag needs for
// a security that is not foreign property in itself (decision 0038).
type OpeningPool struct {
	Taxpayer    TaxpayerID
	Account     AccountID // optional
	Security    SecurityID
	Date        date.Date
	Units       money.Quantity
	ACB         money.Amount
	Attestation string
	Sourced
}

// Kind implements Event.
func (OpeningPool) Kind() Kind { return KindOpeningPool }

// Validate implements Event.
func (e OpeningPool) Validate() error {
	if err := checkID("taxpayer", string(e.Taxpayer)); err != nil {
		return err
	}
	if e.Account != "" {
		if err := checkID("account", string(e.Account)); err != nil {
			return err
		}
	}
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if err := checkDate("date", e.Date); err != nil {
		return err
	}
	if e.Units.IsZero() {
		return cite.ErrInvalidEvent.New("units must be greater than zero")
	}
	if e.Attestation == "" {
		return cite.ErrInvalidEvent.New("attestation is required: say where the ACB comes from (decision 0022)")
	}
	return nil
}

// OpeningLossBalance is a net capital loss from Year, before the journal
// starts, still available to carry forward (decision 0022).
type OpeningLossBalance struct {
	Taxpayer TaxpayerID
	Year     int
	Amount   money.Amount
	Sourced
}

// Kind implements Event.
func (OpeningLossBalance) Kind() Kind { return KindOpeningLossBalance }

// Validate implements Event.
func (e OpeningLossBalance) Validate() error {
	if err := checkID("taxpayer", string(e.Taxpayer)); err != nil {
		return err
	}
	if e.Year <= 0 {
		return cite.ErrInvalidEvent.New("year is required")
	}
	if e.Amount.Sign() <= 0 {
		return cite.ErrInvalidEvent.New("amount must be greater than zero")
	}
	return nil
}

// FXConversion is a broker or bank converting one currency into another in
// one account: FromAmount of FromCurrency given up for ToAmount of
// ToCurrency. On a conversion to or from CAD, the CAD amount is the actual
// cost or proceeds of the foreign currency (decision 0027).
type FXConversion struct {
	Account      AccountID
	Date         date.Date
	FromCurrency string
	FromAmount   money.Amount
	ToCurrency   string
	ToAmount     money.Amount
	Sourced
}

// Kind implements Event.
func (FXConversion) Kind() Kind { return KindFXConversion }

// Validate implements Event.
func (e FXConversion) Validate() error {
	if err := checkID("account", string(e.Account)); err != nil {
		return err
	}
	if err := checkDate("date", e.Date); err != nil {
		return err
	}
	if err := checkCurrency(e.FromCurrency); err != nil {
		return err
	}
	if err := checkCurrency(e.ToCurrency); err != nil {
		return err
	}
	if e.FromCurrency == e.ToCurrency {
		return cite.ErrInvalidEvent.Newf("a conversion needs two different currencies, not %s to %s", e.FromCurrency, e.ToCurrency)
	}
	if err := checkPositive("from_amount", e.FromAmount); err != nil {
		return err
	}
	return checkPositive("to_amount", e.ToAmount)
}

// ForeignCash holds the fields of a receipt or payment of foreign cash in
// one account. Note is an optional description shown on the ledger row.
type ForeignCash struct {
	Account  AccountID
	Date     date.Date
	Currency string
	Amount   money.Amount
	Note     string
}

func (c ForeignCash) validate() error {
	if err := checkID("account", string(c.Account)); err != nil {
		return err
	}
	if err := checkDate("date", c.Date); err != nil {
		return err
	}
	if err := checkForeign(c.Currency); err != nil {
		return err
	}
	return checkPositive("amount", c.Amount)
}

// ForeignCashReceipt is foreign cash arriving in an account other than from
// a sale, conversion or return of capital: a dividend, interest or a
// deposit. It acquires the currency at the translated amount (05 rule 11).
type ForeignCashReceipt struct {
	ForeignCash
	Sourced
}

// Kind implements Event.
func (ForeignCashReceipt) Kind() Kind { return KindForeignCashReceipt }

// Validate implements Event.
func (e ForeignCashReceipt) Validate() error { return e.validate() }

// ForeignCashPayment is foreign cash leaving an account other than for a
// purchase or conversion: a fee, a withdrawal or spending. It disposes of
// the currency at the translated amount (05 rule 11).
type ForeignCashPayment struct {
	ForeignCash
	Sourced
}

// Kind implements Event.
func (ForeignCashPayment) Kind() Kind { return KindForeignCashPayment }

// Validate implements Event.
func (e ForeignCashPayment) Validate() error { return e.validate() }

// ForeignCashTransfer moves foreign cash between two accounts of the same
// taxpayer. It is not a disposition: it changes where the cash is held, not
// what the taxpayer owns (decision 0034).
type ForeignCashTransfer struct {
	FromAccount AccountID
	ToAccount   AccountID
	Date        date.Date
	Currency    string
	Amount      money.Amount
	Sourced
}

// Kind implements Event.
func (ForeignCashTransfer) Kind() Kind { return KindForeignCashTransfer }

// Validate implements Event.
func (e ForeignCashTransfer) Validate() error {
	if err := checkID("from_account", string(e.FromAccount)); err != nil {
		return err
	}
	if err := checkID("to_account", string(e.ToAccount)); err != nil {
		return err
	}
	if e.FromAccount == e.ToAccount {
		return cite.ErrInvalidEvent.Newf("a transfer needs two different accounts, not %s to itself", e.FromAccount)
	}
	if err := checkDate("date", e.Date); err != nil {
		return err
	}
	if err := checkForeign(e.Currency); err != nil {
		return err
	}
	return checkPositive("amount", e.Amount)
}

// OpeningForeignCash is foreign cash held in an account before the journal
// starts: Amount of Currency with an attested CAD cost ACB (decision 0022
// point 4).
type OpeningForeignCash struct {
	Account     AccountID
	Date        date.Date
	Currency    string
	Amount      money.Amount
	ACB         money.Amount
	Attestation string
	Sourced
}

// Kind implements Event.
func (OpeningForeignCash) Kind() Kind { return KindOpeningForeignCash }

// Validate implements Event.
func (e OpeningForeignCash) Validate() error {
	if err := checkID("account", string(e.Account)); err != nil {
		return err
	}
	if err := checkDate("date", e.Date); err != nil {
		return err
	}
	if err := checkForeign(e.Currency); err != nil {
		return err
	}
	if err := checkPositive("amount", e.Amount); err != nil {
		return err
	}
	if e.Attestation == "" {
		return cite.ErrInvalidEvent.New("attestation is required: say where the CAD cost comes from (decision 0022)")
	}
	return nil
}

// T3Slip records what a T3 slip says for one tax year (decision 0045). It
// has no ACB effect: a slip total cannot allocate a return of capital among
// securities or record dates (05 rule 6, Part 7 C). Box 42 is compared with
// the year's return_of_capital events at year end; box 21 is reported on
// its own Schedule 3 line. Security is set only when the slip covers
// exactly one security.
type T3Slip struct {
	Taxpayer TaxpayerID
	Year     int
	Issuer   string
	Security SecurityID
	Box42    *money.Amount // amount resulting in cost base adjustment; may be negative
	Box21    *money.Amount // capital gains; may be negative
	Sourced
}

// Kind implements Event.
func (T3Slip) Kind() Kind { return KindT3Slip }

// Validate implements Event.
func (e T3Slip) Validate() error {
	if err := checkID("taxpayer", string(e.Taxpayer)); err != nil {
		return err
	}
	if e.Year <= 0 {
		return cite.ErrInvalidEvent.New("year is required")
	}
	if strings.TrimSpace(e.Issuer) == "" {
		return cite.ErrInvalidEvent.New("issuer is required")
	}
	if e.Security != "" {
		if err := checkID("security", string(e.Security)); err != nil {
			return err
		}
	}
	if e.Box42 == nil && e.Box21 == nil {
		return cite.ErrInvalidEvent.New("a t3_slip needs box_42 or box_21 (decision 0045)")
	}
	return nil
}
