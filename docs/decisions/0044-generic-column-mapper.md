# 0044 — Generic column mapper

- Status: accepted (PR #7 owner answers, 2026-11-29)
- Plan questions: slice E Q7, Q12
- Kind: engine choice

## Decision

1. A user-written **schema file** (`key: value` lines, `#` comments) names the column for
   each field: date, date format (a Go reference layout, required, never guessed),
   action, account, symbol, quantity, amount (a stated total), commission, currency,
   and optionally settlement date and commission currency. `action <value>: buy|sell|skip`
   lines map the broker's action values. Schemas are saved by the user and reused.
2. **Only `buy`, `sell` and `skip` (Q12).** Conversions, distributions and corporate
   actions need pairing and description parsing that a column map cannot express; they
   need a broker importer built from evidence.
3. **Commission currency (Q7).** 0034 point 3 stands: no broker evidence shows a
   commission in a currency other than the trade's. When the optional
   commission-currency column differs from the trade currency, the row is flagged citing
   0034.
4. Unmapped action values, unparseable dates and amounts with more than 8 decimals flag
   the row (0015, 0040).

## Authority

Decisions 0015, 0034, 0040.
