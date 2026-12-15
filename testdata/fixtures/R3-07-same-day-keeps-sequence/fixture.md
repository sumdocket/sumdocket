as-of: 2025-12-31

# R3-07: same-day trades run in journal order

Rule 3 (ITA 47(1)). Decisions 0007, 0050.

- **synth**: 100 shares bought on 2025-02-03. On 2025-03-03 a sale of 150 shares (seq 6)
  is entered before a buy of 100 shares (seq 7).

What to check: the engine stops with `E.R03.INSUFFICIENT_UNITS`. Same-day events run in
journal order (decision 0007); decision 0050 moves only arrivals of foreign cash, so a
CAD journal's same-day trades keep their order and the sale is of more units than held.
