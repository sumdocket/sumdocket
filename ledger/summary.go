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
	Reasons                 []cite.Code     `json:"reasons"`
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
