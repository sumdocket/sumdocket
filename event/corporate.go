package event

import (
	"slices"
	"strings"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/money"
)

// Route names the provision a reorganization is reported under, chosen
// from the transaction documents (decisions 0025, 0047).
type Route string

// Reorganization routes.
const (
	Route51      Route = "51"      // convertible property, ITA 51(1)
	Route851     Route = "85.1"    // share-for-share exchange, ITA 85.1(1)
	Route8515    Route = "85.1(5)" // foreign share-for-share exchange, ITA 85.1(5)
	Route86      Route = "86"      // reorganization of capital, ITA 86(1)
	Route87      Route = "87"      // amalgamation, ITA 87(4)
	RouteTaxable Route = "taxable" // an exchange no rollover applies to
)

var routes = []Route{Route51, Route851, Route8515, Route86, Route87, RouteTaxable}

// AllowsBoot reports whether the route permits non-share consideration:
// 51(1), 85.1(2)(d) and 87(4) require shares only (decision 0046).
func (r Route) AllowsBoot() bool { return r == Route86 || r == RouteTaxable }

// Received is one security received per old unit: UnitsPerOld new units,
// and either the FMV of one new unit or the issuer's allocation percentage
// for the class (decision 0046 points 3 and 4).
type Received struct {
	Security    SecurityID
	UnitsPerOld money.Quantity
	FMVPerUnit  *money.Amount // optional
	Percent     *money.Amount // optional
}

func (r Received) validate(old SecurityID) error {
	if err := checkID("receive security", string(r.Security)); err != nil {
		return err
	}
	if r.Security == old {
		return cite.ErrInvalidEvent.Newf("receive security %s is the security given up", r.Security)
	}
	if r.UnitsPerOld.IsZero() {
		return cite.ErrInvalidEvent.Newf("units_per_old for %s must be greater than zero", r.Security)
	}
	if r.FMVPerUnit != nil && r.Percent != nil {
		return cite.ErrInvalidEvent.Newf("%s has both fmv_per_unit and allocation_percent; give one", r.Security)
	}
	if r.FMVPerUnit != nil && r.FMVPerUnit.Sign() <= 0 {
		return cite.ErrInvalidEvent.Newf("fmv_per_unit for %s must be greater than zero", r.Security)
	}
	if r.Percent != nil && r.Percent.Sign() <= 0 {
		return cite.ErrInvalidEvent.Newf("allocation_percent for %s must be greater than zero", r.Security)
	}
	return nil
}

// Reorganization is a security-wide exchange of every unit of Security,
// effective on Date, for the Receive securities and BootPerOld non-share
// consideration at FMV, under Route (decisions 0046, 0047). Amounts are in
// Currency. Attest names the document establishing the route.
type Reorganization struct {
	Route      Route
	Security   SecurityID
	Date       date.Date
	Currency   string
	Receive    []Received
	BootPerOld *money.Amount // optional
	Attest     string
	Sourced
}

// Kind implements Event.
func (Reorganization) Kind() Kind { return KindReorganization }

// Validate implements Event.
func (e Reorganization) Validate() error {
	if !slices.Contains(routes, e.Route) {
		return cite.ErrInvalidEvent.Newf("unknown route %q (want 51, 85.1, 85.1(5), 86, 87 or taxable)", e.Route)
	}
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if err := checkDate("date", e.Date); err != nil {
		return err
	}
	if err := checkCurrency(e.Currency); err != nil {
		return err
	}
	if err := checkAttest(e.Attest); err != nil {
		return err
	}
	if len(e.Receive) == 0 {
		return cite.ErrInvalidEvent.New("receive must list at least one security")
	}
	seen := map[SecurityID]bool{}
	fmvs, percents := 0, 0
	total := money.Amount{}
	for _, r := range e.Receive {
		if err := r.validate(e.Security); err != nil {
			return err
		}
		if seen[r.Security] {
			return cite.ErrInvalidEvent.Newf("receive lists %s twice", r.Security)
		}
		seen[r.Security] = true
		if r.FMVPerUnit != nil {
			fmvs++
		}
		if r.Percent != nil {
			percents++
			total = total.Add(*r.Percent)
		}
	}
	n := len(e.Receive)
	switch {
	case fmvs > 0 && percents > 0:
		return cite.ErrInvalidEvent.New("give fmv_per_unit for every received security or allocation_percent for every one, not a mix")
	case percents > 0 && e.Route == RouteTaxable:
		return cite.ErrInvalidEvent.New("a taxable exchange needs fmv_per_unit for every received security: their FMV is the proceeds and the cost (decision 0046)")
	case percents > 0 && percents < n:
		return cite.ErrInvalidEvent.New("allocation_percent must be given for every received security")
	case percents > 0 && total.Cmp(hundred) != 0:
		return cite.ErrInvalidEvent.Newf("allocation percentages sum to %s, not 100", total.Exact())
	case e.Route == RouteTaxable && fmvs < n:
		return cite.ErrInvalidEvent.New("a taxable exchange needs fmv_per_unit for every received security (decision 0046)")
	case percents == 0 && fmvs < n && (n > 1 || fmvs > 0):
		return cite.ErrInvalidEvent.New("two or more received securities need fmv_per_unit (or allocation_percent) for every one (decision 0046)")
	}
	if e.BootPerOld != nil {
		if err := checkPositive("boot_per_old", *e.BootPerOld); err != nil {
			return err
		}
		if !e.Route.AllowsBoot() {
			return cite.ErrInvalidEvent.Newf("route %s allows shares only; boot is allowed on routes 86 and taxable (decision 0046)", e.Route)
		}
	}
	return nil
}

var hundred, _ = money.ParseAmount("100")

// ShareType is a received share's type for ITA 85(1)(g) and (h).
type ShareType string

// Share types.
const (
	SharePreferred ShareType = "preferred"
	ShareCommon    ShareType = "common"
)

// TransferReceived is one class of shares received on an 85(1) transfer:
// Units, their total FMV immediately after, and their type.
type TransferReceived struct {
	Security SecurityID
	Units    money.Quantity
	FMV      money.Amount
	Type     ShareType
}

// ElectedTransfer is one taxpayer's ITA 85(1) transfer of Units of
// Security from Account to a corporation, for the Receive shares and Boot
// at FMV, with the jointly elected amount (decision 0048). FMV is the
// transferred property's at the time of the disposition. Amounts are
// totals in Currency, which must be CAD.
type ElectedTransfer struct {
	Account       AccountID
	Security      SecurityID
	Date          date.Date
	Units         money.Quantity
	Currency      string
	FMV           money.Amount
	ElectedAmount money.Amount
	Receive       []TransferReceived
	Boot          *money.Amount // optional
	Attest        string
	Sourced
}

// Kind implements Event.
func (ElectedTransfer) Kind() Kind { return KindElectedTransfer }

// Validate implements Event.
func (e ElectedTransfer) Validate() error {
	if err := checkID("account", string(e.Account)); err != nil {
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
	if e.Currency != CAD {
		return cite.ErrInvalidEvent.New("an elected_transfer is entered in CAD: the elected amount is agreed in Canadian dollars (decision 0048)")
	}
	if err := checkAttest(e.Attest); err != nil {
		return err
	}
	if len(e.Receive) == 0 {
		return cite.ErrInvalidEvent.New("receive must list the shares received: 85(1) requires consideration that includes shares")
	}
	seen := map[SecurityID]bool{}
	for _, r := range e.Receive {
		if err := checkID("receive security", string(r.Security)); err != nil {
			return err
		}
		if r.Security == e.Security {
			return cite.ErrInvalidEvent.Newf("receive security %s is the property transferred", r.Security)
		}
		if seen[r.Security] {
			return cite.ErrInvalidEvent.Newf("receive lists %s twice", r.Security)
		}
		seen[r.Security] = true
		if r.Units.IsZero() {
			return cite.ErrInvalidEvent.Newf("units for %s must be greater than zero", r.Security)
		}
		if r.Type != SharePreferred && r.Type != ShareCommon {
			return cite.ErrInvalidEvent.Newf("type for %s must be preferred or common", r.Security)
		}
	}
	if e.Boot != nil {
		return checkPositive("boot", *e.Boot)
	}
	return nil
}

// SpinOff is a foreign spin-off of Receive shares to every holder of
// Security on Date, with the FMV per unit of the original shares, both
// immediately after the distribution (decision 0049). Whether ITA 86.1
// applies depends on each taxpayer's SpinOffElection.
type SpinOff struct {
	Security           SecurityID
	Date               date.Date
	Currency           string
	Receive            Received
	OriginalFMVPerUnit money.Amount
	Attest             string
	Sourced
}

// Kind implements Event.
func (SpinOff) Kind() Kind { return KindSpinOff }

// Validate implements Event.
func (e SpinOff) Validate() error {
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if err := checkDate("date", e.Date); err != nil {
		return err
	}
	if err := checkCurrency(e.Currency); err != nil {
		return err
	}
	if err := checkAttest(e.Attest); err != nil {
		return err
	}
	if err := e.Receive.validate(e.Security); err != nil {
		return err
	}
	if e.Receive.Percent != nil || e.Receive.FMVPerUnit == nil {
		return cite.ErrInvalidEvent.New("a spin-off needs fmv_per_unit for the shares received: without the 86.1 election it is their cost (decision 0049)")
	}
	if err := checkPositive("receive fmv_per_unit", *e.Receive.FMVPerUnit); err != nil {
		return err
	}
	return checkPositive("original_fmv_per_unit", e.OriginalFMVPerUnit)
}

// SpinOffElection is Taxpayer's ITA 86.1(2)(f) election for the spin-off
// at journal seq SpinOff, filed with the return for Year (decision 0049).
// Attest names where the election was made.
type SpinOffElection struct {
	Taxpayer TaxpayerID
	SpinOff  Seq
	Year     int
	Attest   string
	Sourced
}

// Kind implements Event.
func (SpinOffElection) Kind() Kind { return KindSpinOffElection }

// Validate implements Event.
func (e SpinOffElection) Validate() error {
	if err := checkID("taxpayer", string(e.Taxpayer)); err != nil {
		return err
	}
	if e.SpinOff <= 0 {
		return cite.ErrInvalidEvent.New("spin_off must be a journal seq")
	}
	if e.Year <= 0 {
		return cite.ErrInvalidEvent.New("year is required")
	}
	return checkAttest(e.Attest)
}

// RolloverElectionOut records that Taxpayer reports the 85.1 exchange at
// journal seq Reorganization at FMV instead of rolling it over: 85.1(1)
// does not apply where the vendor includes any portion of the gain or loss
// in income for the year (decision 0047 point 2). Attest names where the
// gain was reported.
type RolloverElectionOut struct {
	Taxpayer       TaxpayerID
	Reorganization Seq
	Attest         string
	Sourced
}

// Kind implements Event.
func (RolloverElectionOut) Kind() Kind { return KindRolloverElectionOut }

// Validate implements Event.
func (e RolloverElectionOut) Validate() error {
	if err := checkID("taxpayer", string(e.Taxpayer)); err != nil {
		return err
	}
	if e.Reorganization <= 0 {
		return cite.ErrInvalidEvent.New("reorganization must be a journal seq")
	}
	return checkAttest(e.Attest)
}

func checkAttest(s string) error {
	if strings.TrimSpace(s) == "" {
		return cite.ErrInvalidEvent.New("attest is required: name the document that establishes the event and its conditions (decision 0046)")
	}
	return nil
}
