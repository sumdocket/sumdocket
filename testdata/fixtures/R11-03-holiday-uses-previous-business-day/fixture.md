as-of: 2025-12-31
rates: rates.json

# R11-03: a trade on a Bank holiday uses the previous business day's rate

Rule 11 (closest preceding quoted day; CRA Folio S5-F4-C1 para 1.4). Decisions 0024, 0032.

- **05-mech**: the closest-preceding-day rule, for a weekday with no rate.
- **synth**: a US$100 purchase on Canada Day, Tuesday 2025-07-01, a day the rates file
  has no observation; rates 1.3600 on 2025-06-30 and 1.3650 on 2025-07-02; US$100 of
  opening cash at a CAD cost of $136.

What to check: the purchase costs **$136** at the 2025-06-30 rate, with `preceding`
**true**. A one-day gap is well inside the 10-day limit (decision 0032).
