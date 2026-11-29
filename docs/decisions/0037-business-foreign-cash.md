# 0037 — A business-classified trade that moves foreign cash is refused

- Status: accepted (PR #5, 2026-11-29)
- Plan question: none (found while building slice D task D4)
- Kind: engine choice (refusal); 05 is silent

## Decision

A business-classified `buy`, `sell` or `fractional_cash` in a foreign currency, or a
foreign-currency `return_of_capital` on a business-classified security, is refused with
`E.R11.BUSINESS_FOREIGN_CASH`.

Such an event is outside the capital ledger (05 rule 1; decision 0005), but the cash it
spends or brings in would sit in the taxpayer's capital cash pool for that currency
(decision 0034). Dropping the cash would leave every later amount of that currency wrong.
Counting it in the capital pool would decide how business-account foreign currency is
taxed, which 05 does not address. So the engine refuses rather than guess.

A business-classified `reinvested_distribution` moves no cash and is not affected.

## Authority

05 rules 1, 11; decisions 0005, 0034.
