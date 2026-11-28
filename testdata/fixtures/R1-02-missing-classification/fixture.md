as-of: 2025-12-31

# R1-02: a trade with no classification stops the calculation

Rule 1 (ITA 39(1), 39(4)-(6), 9). Decision 0005.

- **05-mech**: "classification, security eligibility and election history require user
  inputs".
- **synth**: the same trades as R1-01, with no `classify` event and no per-event override.

The engine has no default classification, so it stops with
`E.R01.MISSING_CLASSIFICATION` and produces no ledger.
