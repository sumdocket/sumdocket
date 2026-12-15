as-of: 2025-12-31
rates: rates.json

# R11-24: same-day trades keep journal order, even when a sale pays in USD

Rule 11. Decisions 0007, 0034, 0050.

- **05-mech**: foreign cash must be held before it is spent.
- **synth**: US$1,000 converted on 2025-02-03 and spent on 100 shares on 2025-02-04. On
  2025-02-10 a buy of 50 shares for US$600 (seq 7) is entered before a sale of 100 shares
  for US$1,200 (seq 8). Rates 1.3700 and 1.3900 are synthetic.

What to check: the engine stops with `E.R11.INSUFFICIENT_CASH`. Only events that bring in
foreign cash and spend none (a conversion from CAD, a receipt, an opening balance) come
first on their day (decision 0050). A sale is a trade: it keeps its place in journal order
(decision 0007), so its US$1,200 is not available to the buy entered before it.
