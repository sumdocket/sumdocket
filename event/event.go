// Package event defines the v0.1-core journal events and their validation.
//
// Events are immutable value types. Validate checks one event on its own;
// checks that need other events (references, ordering, pool state) belong to
// the journal and the engine. Presence of required input keys is enforced by
// the event-file parser; Validate enforces everything that can be checked on
// the decoded value.
//
// Anything outside v0.1-core is rejected with E.SCOPE.UNSUPPORTED_EVENT, and
// non-CAD amounts with E.SCOPE.NON_CAD (decision 0001).
package event

import (
	"regexp"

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
)

var kinds = []Kind{
	KindDefineTaxpayer, KindDefineAccount, KindDefineSecurity, KindTickerChange,
	KindClassify, KindBuy, KindSell, KindRegisteredRepurchaseDeclaration, KindReversal,
	KindReturnOfCapital, KindReinvestedDistribution, KindSplit, KindFractionalCash,
	KindOpeningPool, KindOpeningLossBalance,
}

// Kinds returns the supported event kinds in canonical order.
func Kinds() []Kind { return append([]Kind(nil), kinds...) }

// Event is a journal event.
type Event interface {
	Kind() Kind
	Validate() error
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

// checkCurrency enforces CAD-only input until FX (rule 11) is in scope.
func checkCurrency(c string) error {
	switch c {
	case "":
		return cite.ErrInvalidEvent.New("currency is required")
	case "CAD":
		return nil
	default:
		return cite.ErrNonCAD.Newf("currency %q: only CAD is supported until FX (05 rule 11) is in scope", c)
	}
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

// DefineTaxpayer declares a taxpayer. SpouseOf optionally declares this
// taxpayer the spouse or common-law partner of another (decision 0002).
type DefineTaxpayer struct {
	ID       TaxpayerID
	SpouseOf TaxpayerID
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
// (decision 0006). Ticker is a display label only.
type DefineSecurity struct {
	ID       SecurityID
	Issuer   string
	Class    string
	Ticker   string
	Currency string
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
// which increases ACB (05 rule 6). PaymentDate is optional and not used.
type ReturnOfCapital struct {
	Security    SecurityID
	RecordDate  date.Date
	PerUnit     money.Amount
	Currency    string
	PaymentDate date.Date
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
	if !e.PaymentDate.IsZero() && e.PaymentDate.Before(e.RecordDate) {
		return cite.ErrInvalidEvent.Newf("payment_date %s is before record_date %s", e.PaymentDate, e.RecordDate)
	}
	return checkCurrency(e.Currency)
}

// ReinvestedDistribution is one distribution reinvested in units in one
// account: Units issued for Amount reinvested (decision 0020). It adds actual
// cost and units to the pool and is a rule 4 acquisition (05 rule 7).
type ReinvestedDistribution struct {
	Account    AccountID
	Security   SecurityID
	RecordDate date.Date
	Units      money.Quantity
	Amount     money.Amount
	Currency   string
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
	return checkCurrency(e.Currency)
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
// (decision 0022; 05 rule 2 forbids unverified broker book value).
type OpeningPool struct {
	Taxpayer    TaxpayerID
	Security    SecurityID
	Date        date.Date
	Units       money.Quantity
	ACB         money.Amount
	Attestation string
}

// Kind implements Event.
func (OpeningPool) Kind() Kind { return KindOpeningPool }

// Validate implements Event.
func (e OpeningPool) Validate() error {
	if err := checkID("taxpayer", string(e.Taxpayer)); err != nil {
		return err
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
