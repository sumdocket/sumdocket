as-of: 2025-12-31
summary: T1 2025

# R6-10: a negative T3 box 42 matched by a negative return of capital

Rule 6 (05-mech: "NEGATIVE box 42 INCREASES ACB by its magnitude"). Decision 0045.
**synth**: all values.

What to check:

- In the ledger, the return of capital of −0.05 per unit on 100 units increases ACB by
  **$5** (R6-03 covers that arithmetic).
- The slip's box 42 of **−$5** equals the **−$5** applied: status `matches`. The signs are
  compared as entered, so a negative slip is never read as a reduction.
- No box 21: no line 17600.
