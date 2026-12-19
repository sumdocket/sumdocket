package engine

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
	"github.com/sumdocket/sumdocket/rulepack"
)

// Rule 13: the T1135 flag (05 rule 13; ITA 233.3; decisions 0030, 0035,
// 0038).
//
// After every event, the engine works out each taxpayer's cost amount of
// specified foreign property: the whole ACB of securities attested as
// foreign property, plus the share of other securities' ACB and of foreign
// cash's ACB held in accounts located outside Canada. Market value plays no
// part. A year's flag uses the largest cost amount in effect at any time in
// the year, including what was carried in on January 1.

// holdings tracks where units and foreign cash are held, by account. A
// disposal larger than an account's holding floors it at zero and is
// recorded as an overdraw: the remainder came from another account, but the
// engine will not guess which (decision 0038).
type holdings struct {
	units     map[accountKey]money.Quantity
	cash      map[cashAccountKey]money.Quantity
	overdraws []overdraw
}

// overdraw is a disposal that took more than its account held.
type overdraw struct {
	seq      event.Seq
	date     date.Date
	taxpayer event.TaxpayerID
	account  event.AccountID
	security event.SecurityID // or, for cash, empty
	currency string           // for cash
}

type cashAccountKey struct {
	taxpayer event.TaxpayerID
	account  event.AccountID
	currency string
}

// floorSub returns q - d, or zero and true when d is more than q.
func floorSub(q, d money.Quantity) (money.Quantity, bool) {
	if left, err := q.Sub(d); err == nil {
		return left, false
	}
	return money.Quantity{}, true
}

func (h *holdings) moveUnits(it item, k accountKey, q money.Quantity, in bool) {
	if in {
		h.units[k] = h.units[k].Add(q)
		return
	}
	var over bool
	if h.units[k], over = floorSub(h.units[k], q); over {
		h.overdraws = append(h.overdraws, overdraw{seq: it.entry.Seq, date: it.date, taxpayer: k.tp, account: k.account, security: k.sec})
	}
}

// moveCash adds (positive) or removes (negative) foreign cash in an account.
func (h *holdings) moveCash(it item, k cashAccountKey, a money.Amount) {
	if a.Sign() >= 0 {
		q, _ := money.QuantityOf(a) // non-negative
		h.cash[k] = h.cash[k].Add(q)
		return
	}
	q, _ := money.QuantityOf(money.Amount{}.Sub(a))
	var over bool
	if h.cash[k], over = floorSub(h.cash[k], q); over {
		h.overdraws = append(h.overdraws, overdraw{seq: it.entry.Seq, date: it.date, taxpayer: k.taxpayer, account: k.account, currency: k.currency})
	}
}

// trackHoldings updates the by-account holdings after event it has been
// applied.
func (s *state) trackHoldings(it item) error {
	h := &s.held
	owner := s.ctx.accountOwner
	cash := func(account event.AccountID, currency string, a money.Amount) {
		if currency != event.CAD {
			h.moveCash(it, cashAccountKey{owner[account], account, currency}, a)
		}
	}
	switch e := it.entry.Event.(type) {
	case event.Buy:
		h.moveUnits(it, accountKey{owner[e.Account], e.Account, e.Security}, e.Quantity, true)
		cash(e.Account, e.Currency, money.Amount{}.Sub(e.Cost.Add(e.Commission)))
	case event.Sell:
		h.moveUnits(it, accountKey{owner[e.Account], e.Account, e.Security}, e.Quantity, false)
		cash(e.Account, e.Currency, e.Proceeds.Sub(e.Commission))
	case event.ReinvestedDistribution:
		h.moveUnits(it, accountKey{owner[e.Account], e.Account, e.Security}, e.Units, true)
	case event.FractionalCash:
		h.moveUnits(it, accountKey{owner[e.Account], e.Account, e.Security}, s.fraction[it.entry.Seq], false)
		cash(e.Account, e.Currency, e.Proceeds)
	case event.OpeningPool:
		h.moveUnits(it, accountKey{e.Taxpayer, e.Account, e.Security}, e.Units, true)
	case event.Split:
		for k, q := range h.units {
			if k.sec == e.Security && !q.IsZero() {
				after, err := q.MulQuo(e.New, e.Old)
				if err != nil {
					return err
				}
				h.units[k] = after
			}
		}
	case event.Reorganization:
		// Foreign boot goes to each account by the units it held, as for a
		// return of capital (decision 0038).
		if e.BootPerOld != nil && e.Currency != event.CAD && !s.ctx.isBusiness(e.Security) {
			for k, q := range h.units {
				if k.sec == e.Security && !q.IsZero() {
					h.moveCash(it, cashAccountKey{k.tp, k.account, e.Currency}, e.BootPerOld.Mul(q))
				}
			}
		}
		return exchangeAccounts(h.units, e.Security, e.Receive)
	case event.SpinOff:
		return distribute(h.units, e.Security, e.Receive)
	case event.ElectedTransfer:
		h.moveUnits(it, accountKey{owner[e.Account], e.Account, e.Security}, e.Units, false)
		for _, r := range e.Receive {
			h.moveUnits(it, accountKey{owner[e.Account], e.Account, r.Security}, r.Units, true)
		}
	case event.ReturnOfCapital:
		// The cash goes to each account by the units it held on the record
		// date (decision 0038). A negative return of capital pays nothing.
		if e.Currency == event.CAD || e.PerUnit.Sign() <= 0 || s.ctx.isBusiness(e.Security) {
			return nil
		}
		for k, q := range h.units {
			if k.sec == e.Security && !q.IsZero() {
				h.moveCash(it, cashAccountKey{k.tp, k.account, e.Currency}, e.PerUnit.Mul(q))
			}
		}
	case event.FXConversion:
		cash(e.Account, e.FromCurrency, money.Amount{}.Sub(e.FromAmount))
		cash(e.Account, e.ToCurrency, e.ToAmount)
	case event.ForeignCashReceipt:
		cash(e.Account, e.Currency, e.Amount)
	case event.ForeignCashPayment:
		cash(e.Account, e.Currency, money.Amount{}.Sub(e.Amount))
	case event.ForeignCashTransfer:
		cash(e.FromAccount, e.Currency, money.Amount{}.Sub(e.Amount))
		cash(e.ToAccount, e.Currency, e.Amount)
	case event.OpeningForeignCash:
		cash(e.Account, e.Currency, e.Amount)
	}
	return nil
}

// t1135Snap is one taxpayer's position after one event.
type t1135Snap struct {
	date     date.Date
	cost     money.Amount
	relevant bool // something the flag depends on is held (decision 0038)

	// Inputs the flag needs but does not have, by name.
	undeclared map[event.SecurityID]bool // no specified_foreign_property attestation
	unlocated  map[event.AccountID]bool  // a holding whose location matters, in an account without location
	business   map[event.SecurityID]bool // business-classified property that would count (decision 0035)
}

// t1135Annual keeps the year's aggregate and its exact last position
// for carry into the next reported year.
type t1135Annual struct {
	last         t1135Snap
	relevant     bool
	maxCost      money.Amount
	firstReached date.Date
	undeclared   map[event.SecurityID]bool
	unlocated    map[event.AccountID]bool
	business     map[event.SecurityID]bool
}

func newT1135Annual() *t1135Annual {
	return &t1135Annual{
		last:       t1135Snap{undeclared: map[event.SecurityID]bool{}, unlocated: map[event.AccountID]bool{}, business: map[event.SecurityID]bool{}},
		undeclared: map[event.SecurityID]bool{}, unlocated: map[event.AccountID]bool{}, business: map[event.SecurityID]bool{},
	}
}

// snapshotT1135 updates every taxpayer's annual position after item it.
func (s *state) snapshotT1135(it item) error {
	year := it.date.Year()
	for tp := range s.ctx.taxpayers {
		years := s.t1135[tp]
		if years == nil {
			years = make(map[int]*t1135Annual)
			s.t1135[tp] = years
		}
		stats := years[year]
		if stats == nil {
			stats = newT1135Annual()
			years[year] = stats
		}
		snap, err := s.position(tp, stats)
		if err != nil {
			return err
		}
		snap.date = it.date
		stats.last = snap
		stats.relevant = stats.relevant || snap.relevant
		if snap.cost.Cmp(stats.maxCost) > 0 {
			stats.maxCost, stats.firstReached = snap.cost, snap.date
		}
	}
	return nil
}

// position computes the same contributions using the last position's
// reusable buffers. Annual refusal unions are separate and unconditional.
func (s *state) position(tp event.TaxpayerID, stats *t1135Annual) (t1135Snap, error) {
	snap := t1135Snap{undeclared: stats.last.undeclared, unlocated: stats.last.unlocated, business: stats.last.business}
	clear(snap.undeclared)
	clear(snap.unlocated)
	clear(snap.business)
	for k, units := range s.held.units {
		if k.tp != tp || units.IsZero() {
			continue
		}
		sfp, attested := s.ctx.foreignProperty[k.sec]
		located := s.ctx.location[k.account]
		if s.ctx.securityCurrency[k.sec] != event.CAD || (attested && sfp) || located == event.OutsideCanada {
			snap.relevant = true
		}
		switch {
		case !attested:
			snap.undeclared[k.sec], stats.undeclared[k.sec] = true, true
		case s.ctx.isBusiness(k.sec):
			if sfp || located == event.OutsideCanada {
				snap.business[k.sec], stats.business[k.sec] = true, true
			}
		case sfp:
			// Counted once per security below, from the whole pool.
		case located == event.OutsideCanada:
			if p := s.pools[poolKey{tp, k.sec}]; p != nil {
				share, err := shareOf(p.ACB, units, p.Units)
				if err != nil {
					return snap, err
				}
				snap.cost = snap.cost.Add(share)
			}
		case located == "":
			snap.unlocated[k.account], stats.unlocated[k.account] = true, true
		}
	}
	for k, p := range s.pools {
		if sfp := s.ctx.foreignProperty[k.security]; k.taxpayer == tp && sfp && !p.Units.IsZero() {
			snap.cost = snap.cost.Add(p.ACB)
		}
	}
	for k, amount := range s.held.cash {
		if k.taxpayer != tp || amount.IsZero() {
			continue
		}
		snap.relevant = true
		switch s.ctx.location[k.account] {
		case event.OutsideCanada:
			if p := s.cash[cashKey{tp, k.currency}]; p != nil {
				share, err := shareOf(p.ACB, amount, p.Units)
				if err != nil {
					return snap, err
				}
				snap.cost = snap.cost.Add(share)
			}
		case "":
			snap.unlocated[k.account], stats.unlocated[k.account] = true, true
		}
	}
	return snap, nil
}

// shareOf returns the part of acb that held of total carries. An empty pool
// has no cost to share: after an overdraw an account can still show units
// or cash the pool no longer has, and the T1135 block is then refused for
// the overdraw (decision 0038), so the zero is never reported.
func shareOf(acb money.Amount, held, total money.Quantity) (money.Amount, error) {
	if total.IsZero() {
		return money.Amount{}, nil
	}
	return acb.MulQuo(held, total)
}

// t1135Flag returns tp's flag for year, a refusal when an input is
// missing, or neither when nothing in the year bears on it (decision 0038).
func (s *state) t1135Flag(tp event.TaxpayerID, year int, pack rulepack.Pack) (*ledger.T1135Flag, *ledger.Refusal) {
	start, _ := date.Parse(fmt.Sprintf("%04d-01-01", year))
	years := s.t1135[tp]
	current := years[year]
	var carried *t1135Annual
	var previous int
	for y, value := range years {
		if y < year && (carried == nil || y > previous) {
			previous, carried = y, value
		}
	}
	if (carried == nil || !carried.last.relevant) && (current == nil || !current.relevant) {
		return nil, nil
	}

	undeclared, unlocated, business := map[event.SecurityID]bool{}, map[event.AccountID]bool{}, map[event.SecurityID]bool{}
	flag := &ledger.T1135Flag{}
	if carried != nil {
		snap := carried.last
		maps.Copy(undeclared, snap.undeclared)
		maps.Copy(unlocated, snap.unlocated)
		maps.Copy(business, snap.business)
		if snap.cost.Cmp(flag.MaxCostAmount) > 0 {
			flag.MaxCostAmount, flag.FirstReached = snap.cost, start
		}
	}
	if current != nil {
		maps.Copy(undeclared, current.undeclared)
		maps.Copy(unlocated, current.unlocated)
		maps.Copy(business, current.business)
		if current.maxCost.Cmp(flag.MaxCostAmount) > 0 {
			flag.MaxCostAmount, flag.FirstReached = current.maxCost, current.firstReached
		}
	}
	switch {
	case len(business) > 0:
		return nil, &ledger.Refusal{Code: cite.ErrBusinessProperty, Message: "business-classified " + names(business) +
			" would count as specified foreign property, unless used or held exclusively in carrying on an active business, which the engine cannot decide (ITA 233.3(1); decision 0035)"}
	case len(undeclared) > 0:
		return nil, &ledger.Refusal{Code: cite.ErrSFPUndeclared, Message: "add specified_foreign_property (true or false) to the define_security of " + names(undeclared) + " (decision 0030)", MissingT1135: &ledger.MissingT1135Facts{Securities: slices.Sorted(maps.Keys(undeclared))}}
	}
	if o, found := s.firstOverdraw(tp, year); found {
		what := string(o.security)
		fix := "in-kind transfers of securities between accounts are not an event yet"
		if o.security == "" {
			what, fix = o.currency+" cash", "enter the foreign_cash_transfer that moved it there"
		}
		return nil, &ledger.Refusal{Code: cite.ErrAccountOverdrawn, Message: fmt.Sprintf(
			"seq %d on %s took more %s out of account %s than it held, so the engine cannot tell where the rest was held; %s (decision 0038)",
			o.seq, o.date, what, o.account, fix)}
	}
	switch {
	case len(unlocated) > 0:
		missing := &ledger.MissingT1135Facts{UnattributedOpening: unlocated[""]}
		for _, id := range slices.Sorted(maps.Keys(unlocated)) {
			if id != "" {
				missing.Accounts = append(missing.Accounts, id)
			}
		}
		return nil, &ledger.Refusal{Code: cite.ErrLocationUndeclared, Message: "add location (canada or foreign) to " + accountNames(unlocated) +
			"; an opening_pool without an account is shown as (opening position) and needs an account (decisions 0030, 0038)", MissingT1135: missing}
	}

	if flag.FirstReached.IsZero() {
		flag.FirstReached = start // never above zero: in effect all year
	}
	flag.Required = flag.MaxCostAmount.Cmp(pack.T1135Threshold) > 0
	switch {
	case !flag.Required:
		flag.Reasons = []cite.Code{cite.T1135NotRequired}
	case flag.MaxCostAmount.Cmp(pack.T1135PartBThreshold) >= 0:
		flag.Part, flag.Reasons = "B required", []cite.Code{cite.T1135Required, cite.T1135PartBRequired}
	default:
		flag.Part, flag.Reasons = "A or B", []cite.Code{cite.T1135Required}
	}
	return flag, nil
}

// firstOverdraw returns tp's first overdraw on or before the end of year of
// a holding whose location matters: foreign cash, or a security not attested
// as foreign property. Earlier years count too, because the per-account sums
// stay wrong afterwards (decision 0038).
func (s *state) firstOverdraw(tp event.TaxpayerID, year int) (overdraw, bool) {
	for _, o := range s.held.overdraws {
		if o.taxpayer != tp || o.date.Year() > year || s.ctx.foreignProperty[o.security] {
			continue
		}
		return o, true
	}
	return overdraw{}, false
}

func names(m map[event.SecurityID]bool) string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		out = append(out, string(k))
	}
	return strings.Join(out, ", ")
}

func accountNames(m map[event.AccountID]bool) string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if k == "" {
			out = append(out, "(opening position)")
		} else {
			out = append(out, "account "+string(k))
		}
	}
	return strings.Join(out, ", ")
}
