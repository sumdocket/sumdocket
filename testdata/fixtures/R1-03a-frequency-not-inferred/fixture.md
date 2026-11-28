as-of: 2025-12-31

# R1-03(a): frequent trading classified capital stays capital

Rule 1 (ITA 39(1), 39(4)-(6), 9). Decision 0005.

- **05-mech**: "the engine must not infer classification solely from trade frequency".
- **synth**: R1-03(b)'s 20 round trips in 2025 (each: buy 10 for $100, sell 10 for $110 or
  $105), with S1 classified capital.

All 40 trades stay in the capital ledger with `R01.CLASS.CAPITAL`. Each round trip
empties the pool and gives a $10 or $5 gain. Every sale is at a gain, so the
superficial-loss rule does not apply. The expected values were computed with plain
fraction arithmetic, independently of the engine.
