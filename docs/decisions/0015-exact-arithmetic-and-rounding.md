# 0015 — Exact arithmetic; fractional units; display rounding

- Status: accepted (PR #1, 2026-11-28)
- Plan questions: Q18, Q20
- Kind: engine choice. **Rounding policy is not law** (05 Part 7 D: "distinguish rounding
  policy from law").

## Decision

1. Money amounts and unit quantities are **exact rationals** internally. No floating
   point anywhere in the calculation path.
2. **Fractional units are supported.** The event file accepts decimal input for
   quantities with at most **8 decimal places**; more precision is a parse error, not a
   silent truncation.
3. Money input in the event file is also decimal, with the **same 8-decimal input
   limit** as quantities, so sub-cent amounts can be entered exactly (confirmed
   2026-11-28). Documented in [docs/event-file-format.md](../event-file-format.md).
4. **Rounding happens only at the display boundary**: default to cents (2 decimals),
   half-up (away from zero on .5). The policy lives in one documented place in the code
   (the money package), and is never applied to intermediate results.
5. Stored and serialized results keep exact values; only the human-readable ledger and
   CLI output round.

## Authority

05 Part 7 D.
