package engine

import (
	"errors"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/money"
)

// Rule 11: foreign-currency amounts (05 rule 11; ITA 261(2); decisions
// 0024, 0031-0033).
//
// Every amount is computed in Canadian dollars. A foreign amount is
// translated at the Bank of Canada rate for its own date, never by
// translating only a gain: a trade at its trade date (decision 0007), a
// distribution at its payment date (decision 0033). Translation is exact;
// rounding is for display only (decision 0015).

// translate converts amounts in currency to CAD, in place, at the rate for
// d. It returns the rate used, or nil when currency is CAD. A missing rate
// stops the computation (slice D plan §1.4).
func (s *state) translate(it item, currency string, d date.Date, amounts ...*money.Amount) (*fx.Translation, error) {
	if currency == event.CAD {
		return nil, nil
	}
	tr, err := s.rates.Rate(currency, d)
	if err != nil {
		var ce *cite.Error
		if errors.As(err, &ce) {
			return nil, ce.Code.Newf("seq %d: %s", it.entry.Seq, ce.Detail)
		}
		return nil, err
	}
	for _, a := range amounts {
		*a = a.Mul(tr.Rate)
	}
	return &tr, nil
}

// fxReasons returns the reason codes for a row translated with tr.
func fxReasons(tr *fx.Translation) []cite.Code {
	switch {
	case tr == nil:
		return nil
	case tr.Preceding:
		return []cite.Code{cite.FXTranslated, cite.FXPrecedingDay}
	default:
		return []cite.Code{cite.FXTranslated}
	}
}

// integratedReasons returns R11.FX.INTEGRATED_CONVERSION for a buy or sell
// traded in Canadian dollars of a security priced in another currency: the
// broker converted as part of the trade, so the CAD amount is the cost or
// proceeds and no rate is applied (decision 0043, pending confirmation by a
// Canadian tax specialist).
func (s *state) integratedReasons(it item, currency string, sec event.SecurityID) []cite.Code {
	k := it.entry.Event.Kind()
	if (k != event.KindBuy && k != event.KindSell) || currency != event.CAD || s.ctx.securityCurrency[sec] == event.CAD {
		return nil
	}
	return []cite.Code{cite.FXIntegrated}
}
