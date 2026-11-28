as-of: 2025-12-31
rates: rates.json

# R11-19: a trade inside a gap of more than 10 days between rates stops the calculation

Decision 0032 (measured: the longest ordinary gap in ten years of Bank data is 5 days).

- **synth**: FXUSDCAD observations on 2025-02-03 and 2025-02-14, 11 days apart, and a
  US$100 purchase on 2025-02-10.

No rate was ordinarily quoted for that period (or the file was cut), so the closest
preceding day does not apply. The engine stops with **E.R11.RATE_GAP**, whose message says
the currency was not being quoted for that period. A 5-day holiday gap is fine; R11-03
shows a one-day one.
