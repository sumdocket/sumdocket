# 0033 — Which date's rate: trade date for trades, payment date for distributions

- Status: accepted (PR #5 owner answers, 2026-11-28)
- Plan questions: slice D Q7, Q13; the R11-13 classification caveat
- Kind: engine choice. Distribution dates are partly a documented known limitation.

## Decision

1. **Trades (Q13).** A buy or sell in a foreign currency, with its commission, is
   translated at the rate for its **trade date**, following decision 0007. The settlement
   date is not used.
2. **Distributions (Q7).** A `return_of_capital` or `reinvested_distribution` in a
   foreign currency is translated at the rate for its **payment date**. A foreign-currency
   distribution without `payment_date` is refused (`E.EVENT.INVALID`). CAD events are
   unchanged, and `payment_date` stays optional for them.

   Decision 0020 is unchanged: the record date still sets the processing order, the rule
   pack and the units the distribution applies to. Only the exchange rate uses the
   payment date.

   Grounds: Folio S5-F4-C1 ¶1.3 and ¶1.8 translate at the rate for "the day on which the
   relevant amount arises". CRA TI 2014-0539951E5 says a dividend arises when actually
   paid, and ITA 90(1) taxes foreign dividends on receipt.
3. **Known limitation, return of capital.** No authority fixes the date for a return of
   capital, which is an ACB reduction rather than income. The adjustedcostbase.ca author
   says he is unsure whether record date or payment date is better (June 2021). The
   payment date is used by analogy with dividends, and each foreign-currency
   return-of-capital row carries `R11.FX.ROC_DATE_LIMITATION`, which names this
   decision. A later finding supersedes this record with a new one.
4. **Return of capital classification is user-attested.** A US broker's "return of
   capital" label does not establish a return of capital for Canadian tax. CRA TI 9711965
   says it is a question of corporate law, not US tax law, and commentary treats many
   foreign-fund ROC amounts as foreign income with no ACB effect. The engine applies
   whatever the user enters as `return_of_capital`. Fixture R11-13 assumes a genuine
   Canadian-tax return of capital and says so.

## Authority

05 rules 6, 11; Folio S5-F4-C1 ¶1.3, ¶1.8; ITA 90(1); CRA TI 2014-0539951E5 and TI 9711965
(administrative, via taxinterpretations.com, from the PR #5 research pass); decisions 0007,
0020.
