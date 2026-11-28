as-of: 2025-12-31

# R1-01: business-classified trades are excluded from the capital ledger

Rule 1, Classification precedes ACB (ITA 39(1), 9). Decision 0005.

- **05-ex**: "a $1,000 business profit is not reduced to $500 by the capital-gains
  inclusion rate".
- **synth**: the trade amounts (buy 100 for $1,000, sell 100 for $2,000, giving a $1,000
  profit), the dates and the quantity.

S1 is classified business, so neither trade enters the capital ledger. No pool, no
capital gain and no halved figure appear anywhere; both events are listed as excluded
with `R01.CLASS.BUSINESS_EXCLUDED`. Computing business income is outside v0.1-core.
