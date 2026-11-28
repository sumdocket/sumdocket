as-of: 2025-12-31

# R4-12: one repurchase counting toward two loss sales stops the calculation

Rule 4 (ITA 54 "superficial loss"). Decision 0018.

- **05-mech**: 05 Part 7 B leaves overlapping sales unresolved.
- **synth**: T1 buys 200 for $2,000, sells 100 at a loss on 2025-06-01 and 100 more on
  2025-06-10, then buys 100 back on 2025-06-15 and holds them.

The 2025-06-15 purchase is in both sales' windows and would deny both losses. The engine
stops with `E.R04.OVERLAPPING_WINDOWS` instead of choosing an allocation.
