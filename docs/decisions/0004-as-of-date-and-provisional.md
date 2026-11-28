# 0004 — Required as-of date; provisional results

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q7
- Kind: engine choice

## Decision

1. Every computation takes an explicit **as-of date**. The library API requires it and
   the CLI requires `--as-of YYYY-MM-DD`. The engine never reads the system clock.
2. A superficial-loss window whose end (sale date + 30 days) falls after the as-of date
   is **open**. While it is open the engine shows the denial computed from the events
   known at the as-of date, and flags the sale and every row that depends on it as
   **provisional** with `R04.SL.PROVISIONAL` (option (a) in the plan).
3. Once the as-of date is on or after the window end, the result is **final**.
4. A year whose results depend on any open window is itself provisional, including when
   the window crosses year-end (04 §4 year-end; 05 rule 4 "including across year-end").

## Rationale

Determinism (04 §2): identical inputs must give identical outputs, so "now" has to be an
input. 05 rule 4 says the result is finalized only after the forward window closes.

## Interaction

Decision 0009: a loss sale with an open window and no registered-repurchase declaration
is an error, not a provisional result.

## Authority

ITA 54 "superficial loss" (the window); 05 rule 4.
