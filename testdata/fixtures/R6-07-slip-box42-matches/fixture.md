as-of: 2025-12-31
summary: T1 2025

# R6-07: T3 box 42 equals the year's return of capital

Rule 6, Return of capital and T3 box 42 (ITA 53(2)(h)(i.1); CRA "Tax treatment of mutual
funds"). Decision 0045.

- **05-mech**: "A consolidated broker T3 total cannot establish allocation among
  securities"; Part 7 C: "flag unallocatable amounts for human confirmation rather than
  guessing". A slip is recorded, never applied.
- **synth**: all values.

What to check:

- In the ledger, the two return-of-capital events reduce the pool by **$10** (0.10 × 100) and **$5**
  (0.05 × 100): ACB **$985**. The slip changes nothing.
- The T3 check: box 42 **$15** equals the **$15** applied: status `matches`.
- Box 21 **$40** appears as Schedule 3 line **17600**, apart from the share lines, and is
  not in the totals (net gain **$0**).
