as-of: 2025-12-31

# R1-03(b): frequent trading does not imply business treatment

Rule 1 (ITA 39(1), 39(4)-(6), 9). Decision 0005.

- **05-mech**: "the engine must not infer classification solely from trade frequency".
- **synth**: 20 buy/sell round trips in 2025 (40 trades, all at a gain), unclassified.

However many trades there are, an unclassified security stops the calculation with
`E.R01.MISSING_CLASSIFICATION`. It is never treated as business by inference. Part (a),
the same trades classified capital, is fixture R1-03a.
