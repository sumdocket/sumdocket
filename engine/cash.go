package engine

import (
	"cmp"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/money"
)

// Rule 11: foreign currency is property (05 rule 11, design fact 2; ITA
// 39(2); decisions 0027, 0028, 0034).
//
// Each taxpayer has one pool per foreign currency across their taxable
// accounts, averaged like identical securities (ITA 47(1)). Paying for a
// purchase, converting or paying out foreign cash disposes of it: the gain
// or loss is its CAD proceeds minus the pool's average cost. Receiving it
// from a sale, a return of capital, a conversion or a receipt acquires it.
// Moving it between the taxpayer's own accounts is not a disposition. Rule
// 4 is not applied to currency losses (decision 0028).

type cashKey struct {
	taxpayer event.TaxpayerID
	currency string
}

func (s *state) cashPool(tp event.TaxpayerID, currency string) *ledger.CashPool {
	k := cashKey{tp, currency}
	if p, ok := s.cash[k]; ok {
		return p
	}
	p := &ledger.CashPool{Taxpayer: tp, Currency: currency}
	s.cash[k] = p
	return p
}

// acquireCash adds amount of currency to tp's pool at CAD cost. tr is the
// rate that set the cost, or nil when the cost is actual CAD.
func (s *state) acquireCash(it item, tp event.TaxpayerID, currency string, amount money.Amount, cost money.Amount, tr *fx.Translation, note string, reasons ...cite.Code) error {
	units, err := money.QuantityOf(amount)
	if err != nil {
		return err
	}
	p := s.cashPool(tp, currency)
	p.Units = p.Units.Add(units)
	p.ACB = p.ACB.Add(cost)
	p.Rows = append(p.Rows, ledger.Row{
		Seq: it.entry.Seq, Date: it.date, Event: string(it.entry.Event.Kind()),
		UnitsIn: units, ACBDelta: cost, UnitsAfter: p.Units, ACBAfter: p.ACB,
		FX: tr, Status: ledger.Final, Note: note,
		Reasons: append(append([]cite.Code{cite.CashAcquired}, reasons...), fxReasons(tr)...),
	})
	return nil
}

// disposeCash removes amount of currency from tp's pool for CAD proceeds
// and records the gain or loss. Disposing of cash the taxpayer does not
// hold is refused (like an oversell, decision 0010). A zero amount, such as
// a purchase that cost nothing, disposes of nothing and records nothing.
func (s *state) disposeCash(it item, tp event.TaxpayerID, currency string, amount money.Amount, proceeds money.Amount, tr *fx.Translation, note string, reasons ...cite.Code) error {
	units, err := money.QuantityOf(amount)
	if err != nil || units.IsZero() {
		return err
	}
	p := s.cashPool(tp, currency)
	remaining, err := p.Units.Sub(units)
	if err != nil {
		return cite.ErrInsufficientCash.Newf("seq %d: %s needs %s %s but taxpayer %s holds %s %s; enter the conversion, receipt or opening balance that supplied it (decision 0034)",
			it.entry.Seq, it.entry.Event.Kind(), units, currency, tp, p.Units, currency)
	}
	allocated, err := p.ACB.MulQuo(units, p.Units) // p.Units >= units > 0
	if err != nil {
		return err
	}
	gain := proceeds.Sub(allocated)
	p.Units, p.ACB = remaining, p.ACB.Sub(allocated)
	codes := append([]cite.Code{cite.CashDisposed}, reasons...)
	switch gain.Sign() {
	case 1:
		codes = append(codes, cite.CashGain)
	case -1:
		codes = append(codes, cite.CashLoss, cite.CashRule4NotApplied)
	}
	p.Rows = append(p.Rows, ledger.Row{
		Seq: it.entry.Seq, Date: it.date, Event: string(it.entry.Event.Kind()),
		UnitsOut: units, ACBDelta: money.Amount{}.Sub(allocated), UnitsAfter: p.Units, ACBAfter: p.ACB,
		Disposition: &ledger.Disposition{Proceeds: proceeds, ACBAllocated: allocated, GainLoss: gain, Allowed: gain},
		FX:          tr, Status: ledger.Final, Note: note,
		Reasons: append(codes, fxReasons(tr)...),
	})
	return nil
}

// saleCash records the foreign cash a sale leaves in the account: the net of
// proceeds and commission, acquired at its CAD value. A commission larger
// than the proceeds is paid out of the pool instead.
func (s *state) saleCash(it item, tp event.TaxpayerID, currency string, foreignNet, cadNet money.Amount, tr *fx.Translation) error {
	switch {
	case tr == nil || foreignNet.IsZero():
		return nil
	case foreignNet.Sign() > 0:
		return s.acquireCash(it, tp, currency, foreignNet, cadNet, tr, "")
	default:
		zero := money.Amount{}
		return s.disposeCash(it, tp, currency, zero.Sub(foreignNet), zero.Sub(cadNet), tr, "")
	}
}

// conversion applies an fx_conversion. To or from CAD, the CAD side is the
// actual cost or proceeds (decision 0027 points 1-2). Between two foreign
// currencies, the CAD value of what was given up, at the day's rate, is both
// its proceeds and the cost of what was received (point 3).
func (s *state) conversion(it item, c event.FXConversion) error {
	tp := s.ctx.accountOwner[c.Account]
	switch {
	case c.FromCurrency == event.CAD:
		return s.acquireCash(it, tp, c.ToCurrency, c.ToAmount, c.FromAmount, nil, "", cite.CashActualCAD)
	case c.ToCurrency == event.CAD:
		return s.disposeCash(it, tp, c.FromCurrency, c.FromAmount, c.ToAmount, nil, "", cite.CashActualCAD)
	}
	cad := c.FromAmount
	tr, err := s.translate(it, c.FromCurrency, it.date, &cad)
	if err != nil {
		return err
	}
	if err := s.disposeCash(it, tp, c.FromCurrency, c.FromAmount, cad, tr, ""); err != nil {
		return err
	}
	return s.acquireCash(it, tp, c.ToCurrency, c.ToAmount, cad, tr, "")
}

// receiptOrPayment applies a foreign cash receipt (acquire) or payment
// (dispose) at the day's rate.
func (s *state) receiptOrPayment(it item, c event.ForeignCash, receipt bool) error {
	cad := c.Amount
	tr, err := s.translate(it, c.Currency, it.date, &cad)
	if err != nil {
		return err
	}
	tp := s.ctx.accountOwner[c.Account]
	if receipt {
		return s.acquireCash(it, tp, c.Currency, c.Amount, cad, tr, c.Note)
	}
	return s.disposeCash(it, tp, c.Currency, c.Amount, cad, tr, c.Note)
}

// transfer records a move between the taxpayer's own accounts. The pool's
// units and ACB do not change and no rate is used (decision 0034); the row
// is there so the move is visible.
func (s *state) transfer(it item, t event.ForeignCashTransfer) error {
	tp := s.ctx.accountOwner[t.FromAccount] // the journal checked both accounts are tp's
	p := s.cashPool(tp, t.Currency)
	units, err := money.QuantityOf(t.Amount)
	if err != nil {
		return err
	}
	if units.Cmp(p.Units) > 0 {
		return cite.ErrInsufficientCash.Newf("seq %d: transfers %s %s but taxpayer %s holds %s %s (decision 0034)",
			it.entry.Seq, units, t.Currency, tp, p.Units, t.Currency)
	}
	p.Rows = append(p.Rows, ledger.Row{
		Seq: it.entry.Seq, Date: it.date, Event: string(event.KindForeignCashTransfer),
		UnitsAfter: p.Units, ACBAfter: p.ACB, Status: ledger.Final,
		Note:    string(t.FromAccount) + " to " + string(t.ToAccount),
		Reasons: []cite.Code{cite.CashTransfer},
	})
	return nil
}

// openingCash carries in foreign cash held before the journal starts, with
// its attested CAD cost (decision 0022 point 4). Openings come before any
// other activity in the pool; there may be one per account.
func (s *state) openingCash(it item, o event.OpeningForeignCash) error {
	tp := s.ctx.accountOwner[o.Account]
	if p, exists := s.cash[cashKey{tp, o.Currency}]; exists && !onlyOpenings(p.Rows, event.KindOpeningForeignCash) {
		return cite.ErrOpeningNotFirst.Newf("seq %d: opening %s cash for %s comes after other activity in that pool", it.entry.Seq, o.Currency, tp)
	}
	return s.acquireCash(it, tp, o.Currency, o.Amount, o.ACB, nil, o.Attestation, cite.ACBOpeningAttested)
}

// businessForeignCash refuses a business-classified event that moves
// foreign cash (decision 0037). The event is outside the capital ledger, but
// the cash it spends or brings in is in the capital cash pool; dropping it
// would leave every later amount of that currency wrong, and 05 does not say
// how business-account currency should be treated.
func (s *state) businessForeignCash(it item) error {
	var currency string
	business := s.classOf[it.entry.Seq] == event.Business
	switch e := it.entry.Event.(type) {
	case event.Buy:
		currency = e.Currency
	case event.Sell:
		currency = e.Currency
	case event.FractionalCash:
		currency = e.Currency
	case event.ReturnOfCapital:
		currency, business = e.Currency, s.ctx.isBusiness(e.Security)
	}
	if business && currency != "" && currency != event.CAD {
		return cite.ErrBusinessForeignCash.Newf("seq %d: a business-classified %s moves %s cash, and the treatment of business-account foreign currency is not specified (decision 0037)",
			it.entry.Seq, it.entry.Event.Kind(), currency)
	}
	return nil
}

// onlyOpenings reports whether every row is an opening of kind k.
func onlyOpenings(rows []ledger.Row, k event.Kind) bool {
	for _, r := range rows {
		if r.Event != string(k) {
			return false
		}
	}
	return true
}

// cashPools returns the cash pools by taxpayer and currency, or nil.
func (s *state) cashPools() []ledger.CashPool {
	var out []ledger.CashPool
	for _, p := range s.cash {
		out = append(out, *p)
	}
	slices.SortFunc(out, func(a, b ledger.CashPool) int {
		return cmp.Or(cmp.Compare(a.Taxpayer, b.Taxpayer), cmp.Compare(a.Currency, b.Currency))
	})
	return out
}
