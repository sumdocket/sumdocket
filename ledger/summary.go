package ledger

import (
	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/money"
)

// YearSummary is one taxpayer's capital gains summary for one tax year
// (05 rules 12, 19 and 20). Losses are negative. NetCapitalLoss and the
// earlier balances are in ITA 111 terms: the allowable amount, at the
// year's inclusion rate.
type YearSummary struct {
	Taxpayer      event.TaxpayerID `json:"taxpayer"`
	Year          int              `json:"year"`
	AsOf          date.Date        `json:"as_of"`
	Provisional   bool             `json:"provisional"`
	Dispositions  []Disposed       `json:"dispositions"`
	TotalProceeds money.Amount     `json:"total_proceeds"`
	TotalGains    money.Amount     `json:"total_gains"`
	TotalLosses   money.Amount     `json:"total_losses"`
	// Currency is present when the taxpayer disposed of foreign currency in
	// the year (05 rule 11).
	Currency *CurrencySummary `json:"currency,omitempty"`
	// NetGainOrLoss is the share and fund net (TotalGains + TotalLosses)
	// plus the reportable currency gain or loss.
	NetGainOrLoss      money.Amount   `json:"net_gain_or_loss"`
	InclusionRate      money.Quantity `json:"inclusion_rate"`
	TaxableCapitalGain money.Amount   `json:"taxable_capital_gain"`
	NetCapitalLoss     money.Amount   `json:"net_capital_loss"`
	// EarlierNetCapitalLosses are available to carry forward. They are
	// reported, not applied (decision 0022).
	EarlierNetCapitalLosses []LossBalance   `json:"earlier_net_capital_losses"`
	Schedule3               []Schedule3Line `json:"schedule3,omitempty"`
	// T1135 is the foreign-property flag (05 rule 13), present only when the
	// year has something it depends on (decision 0038). T1135Refused is set
	// instead when an input it needs is missing; the rest of the summary
	// still stands.
	// T3 is present when the taxpayer entered T3 slips for the year
	// (decision 0045).
	T3 *T3Summary `json:"t3,omitempty"`
	// DividendsInKind lists spin-off shares received without the 86.1
	// election: income for the taxpayer to report, outside the capital
	// totals (decision 0049).
	DividendsInKind []DividendInKind `json:"dividends_in_kind,omitempty"`
	T1135           *T1135Flag       `json:"t1135,omitempty"`
	T1135Refused    *Refusal         `json:"t1135_refused,omitempty"`
	Reasons         []cite.Code      `json:"reasons"`
}

// CurrencySummary nets one year's foreign currency gains and losses (ITA
// 39(2)) across currencies and applies the $200 exclusion (ITA 39(1.1);
// decision 0029). Losses are negative.
type CurrencySummary struct {
	Proceeds   money.Amount `json:"proceeds"` // total CAD proceeds of the year's currency dispositions (decision 0036)
	Gains      money.Amount `json:"gains"`
	Losses     money.Amount `json:"losses"`
	Net        money.Amount `json:"net"`
	Excluded   money.Amount `json:"excluded"` // the part of Net that is not reported
	Reportable money.Amount `json:"reportable"`
	Note       string       `json:"note"`
	Reasons    []cite.Code  `json:"reasons"`
}

// T3Summary is what the year's T3 slips say and how box 42 compares with
// the return-of-capital events (decision 0045). Nothing in it changes ACB,
// and CapitalGains is not part of the totals above it.
type T3Summary struct {
	CapitalGains money.Amount `json:"capital_gains"` // total of box 21
	Checks       []Box42Check `json:"box_42_checks"`
	Note         string       `json:"note"`
	Reasons      []cite.Code  `json:"reasons"`
}

// Box42 check statuses.
const (
	Box42Matches       = "matches"
	Box42Differs       = "differs"
	Box42Unallocatable = "unallocatable"
)

// Box42Check compares one slip's box 42 with the year's return-of-capital
// adjustments to the taxpayer's pool of its security.
type Box42Check struct {
	Seq        event.Seq        `json:"seq"`
	Issuer     string           `json:"issuer"`
	Security   event.SecurityID `json:"security,omitempty"`
	Box42      money.Amount     `json:"box_42"`
	ROCApplied money.Amount     `json:"roc_applied"`
	Status     string           `json:"status"`
	Reasons    []cite.Code      `json:"reasons"`
}

// T1135Flag says whether Form T1135 is required for the year and which part
// (decision 0030). Part is "B required" or "A or B", or empty when the form
// is not required.
type T1135Flag struct {
	MaxCostAmount money.Amount `json:"max_cost_amount"`
	FirstReached  date.Date    `json:"first_reached"`
	Required      bool         `json:"required"`
	Part          string       `json:"part,omitempty"`
	Reasons       []cite.Code  `json:"reasons"`
}

// Refusal is an engine refusal inside an otherwise complete output.
type Refusal struct {
	Code    cite.ErrorCode `json:"code"`
	Message string         `json:"message"`
	// MissingT1135 provides exact actionable and unattributed targets to
	// Go callers. It is not a change to the existing CLI JSON format.
	MissingT1135 *MissingT1135Facts `json:"-"`
}

// MissingT1135Facts describes unresolved historical declarations; these
// identifiers are not inferred from the refusal's display text.
type MissingT1135Facts struct {
	Securities          []event.SecurityID
	Accounts            []event.AccountID
	UnattributedOpening bool
}

// Disposed is one actual or deemed disposition in the year: the record
// 05 rule 20 requires.
type Disposed struct {
	Seq               event.Seq        `json:"seq"`
	Date              date.Date        `json:"date"`
	Security          event.SecurityID `json:"security"`
	Ticker            string           `json:"ticker,omitempty"`
	Event             string           `json:"event"`
	Units             money.Quantity   `json:"units"`
	Proceeds          money.Amount     `json:"proceeds"`
	ACBAllocated      money.Amount     `json:"acb_allocated"`
	Outlays           money.Amount     `json:"outlays"`
	GainLoss          money.Amount     `json:"gain_loss"`
	Denied            money.Amount     `json:"denied"`
	PermanentlyDenied money.Amount     `json:"permanently_denied"`
	Allowed           money.Amount     `json:"allowed"`
	Status            Status           `json:"status"`
}

// DividendInKind is spin-off shares received without the 86.1 election:
// their FMV, in CAD, is a dividend in kind (ITA 52(2); decision 0049).
type DividendInKind struct {
	Seq      event.Seq        `json:"seq"`
	Date     date.Date        `json:"date"`
	Security event.SecurityID `json:"security"`
	Amount   money.Amount     `json:"amount"`
	Reasons  []cite.Code      `json:"reasons"`
}

// LossBalance is one year's net capital loss.
type LossBalance struct {
	Year           int          `json:"year"`
	NetCapitalLoss money.Amount `json:"net_capital_loss"`
	Source         string       `json:"source"`
}

// Schedule3Line is one Schedule 3 line and its amount.
type Schedule3Line struct {
	Line        string       `json:"line"`
	Description string       `json:"description"`
	Amount      money.Amount `json:"amount"`
}
