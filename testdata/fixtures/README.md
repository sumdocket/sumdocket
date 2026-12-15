# Golden fixtures

Every fixture here is a worked example you can check by hand. Each one is a small journal
of events plus the exact ledger Sumdocket must produce from it. Most are taken from the
worked examples in the project's tax rule inventory ("05"), with the statute or CRA
source for every number. The test suite runs all of them on every change
(`go test ./...`), so a fixture that passes is a calculation the engine gets right.

If you think a fixture is wrong, open an issue. That is exactly what they are for.

## Layout

One directory per fixture, named by rule and case (`R2-01-commissions`):

| File | Contents |
|---|---|
| `fixture.md` | First line `as-of: YYYY-MM-DD` (the date the ledger is computed for); then, before the first blank line, `summary: <taxpayer> <year>` for a year-summary fixture and a `rates: <file>` line for each Bank of Canada rates file it uses; then what the case tests, where its numbers come from, and which values are synthetic |
| `events.jsonl` | The input journal, one event per line ([format](../../docs/event-file-format.md)). Line *n* is journal sequence number *n*. |
| `expected.json` | The exact ledger (or, with a `summary:` line, year summary) the engine must produce, **or** |
| `expected-error` | The engine error code it must stop with, e.g. `E.R03.INSUFFICIENT_UNITS` |
| `rates.json` | For foreign-currency fixtures: a rates file in the Bank of Canada Valet layout ([format](../../docs/plan/slice-d-fx.md)). The rates in fixtures are synthetic (decision 0012). |

Expected files are written by hand from the sources. The tests never regenerate them.

## Provenance labels

`fixture.md` labels where each number comes from:

- **05-ex**: taken directly from a worked example in 05.
- **05-mech**: derived from 05's description of the rule; 05 has no worked example for it.
- **synth**: a value 05 does not give (a date, a quantity, an amount), chosen so the
  example's stated results hold exactly (decision 0012).

## Reading `expected.json`

All amounts are exact CAD values as decimal strings. A value that does not terminate in
decimal is written as a fraction, e.g. `"100/3"`. Nothing in this file is rounded.

- `pools`: one per taxpayer and security (ITA 47(1) pooling; there are no lots). `units`
  and `acb` are the pool's totals at the as-of date.
- `rows`: one per event in processing order: trade date, then journal sequence
  (decision 0007), with arrivals of foreign cash first on their date (decision 0050).
  - `units_in` / `units_out`: units added or removed.
  - `acb_delta`: the change to the pool's ACB.
  - `units_after` / `acb_after`: the running totals.
- `disposition`: on sale rows. `gain_loss` is before the superficial-loss rule; `denied`,
  `permanently_denied` and `allowed` are after it. Losses are negative.
- `status`: `final`, or `provisional` while a superficial-loss window is still open at the
  as-of date (decision 0004).
- `reasons`: the reason codes behind the row. Each code maps to the statute and CRA
  sources it implements; the full list with links is in
  [`cite/testdata/registry.golden`](../../cite/testdata/registry.golden).
- `fx`: on rows with foreign amounts, the exchange rate used: the series (`FXUSDCAD`), the
  date of the amount (`leg_date`), the date of the rate (`observed_date`, earlier when
  `preceding` is true), the rate exactly as published, and the rates file's name and
  SHA-256 (05 rule 11; decision 0024).
- `cash`: present only when there is foreign cash. One pool per taxpayer and currency
  (decision 0034): `units` are amounts of the currency, `acb` its CAD cost. Its rows have
  the same shape as security rows; a `disposition` there is a currency gain or loss.
- `excluded`: events kept out of the capital ledger (for example, business-classified
  trades), with their reasons.

## Reading a year summary

Summary fixtures (`R12-*`, `R13-*`, `R19-*`, `R20-*`, and `R11-09` to `R11-11`) expect one taxpayer's year:

- `dispositions`: every actual and deemed disposition in the year, with proceeds,
  allocated ACB, outlays, gain or loss, superficial-loss denial and allowed amount (05
  rule 20).
- `currency`: present when foreign currency was disposed of in the year. Its gains and
  losses are netted across currencies, and only the part beyond $200 either way is
  `reportable` (ITA 39(1.1); decision 0029). `proceeds` is the year's total CAD proceeds of
  currency dispositions (decision 0036).
- `net_gain_or_loss`: the total of the allowed amounts, plus the reportable currency gain
  or loss.
- `taxable_capital_gain` or `net_capital_loss`: the net at the year's
  `inclusion_rate` (ITA 38, 111).
- `earlier_net_capital_losses`: losses from earlier years. They are reported, not
  applied; applying them is your election on the return (decision 0022).
- `schedule3`: the year's line numbers, present only when the mapping has been verified
  against that year's CRA guide (decision 0023). Shares and funds are on 13199/13200;
  for 2025, a reportable currency gain or loss is on line 6, 15199/15300 (decision 0036).

- `t1135`: present only when something the T1135 flag depends on is held in the year
  (decision 0038). `max_cost_amount` is the largest cost amount of specified foreign
  property in effect at any time in the year (cost, not market value), first reached on
  `first_reached`; `required` is true above $100,000, and `part` is `"B required"` at
  $250,000 or more, otherwise `"A or B"` (decision 0030). When an attestation it needs is
  missing, `t1135_refused` gives the error code and what to add instead.

Fixture numbers follow the slice plans, so some numbers are not used. R11-16 and R11-17
were planned separately and are covered by R11-10 (a net currency gain within $200: no line
6) and R11-09 (line 6 with 15199 = $1,600 and 15300 = $100). See the "As built" note in
[`docs/plan/slice-d-fx.md`](../../docs/plan/slice-d-fx.md) §5.

Engine behaviour choices that the law leaves open are documented in
[`docs/decisions`](../../docs/decisions/README.md).
