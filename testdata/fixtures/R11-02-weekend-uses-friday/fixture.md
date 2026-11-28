as-of: 2025-12-31
rates: rates.json

# R11-02: a trade on a Saturday uses Friday's rate

Rule 11 (05: "where a rate is ordinarily quoted but absent that day, use the closest
preceding quoted day"; CRA Folio S5-F4-C1 para 1.4). Decisions 0024, 0032.

- **05-mech**: the closest-preceding-day rule.
- **synth**: a US$100 purchase on Saturday 2025-02-08; rates 1.4300 on Friday 2025-02-07
  and 1.4400 on Monday 2025-02-10; US$100 of opening cash at a CAD cost of $143.

What to check: the purchase costs **$143** (100 x 1.43, Friday's rate), and its `fx` block
shows `observed_date` 2025-02-07, `preceding` **true** and R11.FX.PRECEDING_DAY. Friday's
rate is used only because Monday's observation proves no rate was published in between.
