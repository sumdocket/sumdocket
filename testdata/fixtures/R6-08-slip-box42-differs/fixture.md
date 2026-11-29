as-of: 2025-12-31
summary: T1 2025

# R6-08: T3 box 42 differs from the year's return of capital

Rule 6. Decision 0045. **synth**: all values.

What to check:

- In the ledger, ACB is still **$985**: the slip's **$20** is not applied.
- The check shows box 42 **$20** against **$15** applied: status `differs`, with
  `R06.SLIP.BOX42_MISMATCH` telling the user to check the issuer's per-unit breakdown.
- No box 21, so no line 17600 and no `R20.REPORT.T3_CAPITAL_GAINS`.
