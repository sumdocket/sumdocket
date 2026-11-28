# 0011 — Commissions as fields on Buy/Sell

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q14
- Kind: engine choice (representation of a statutory rule)

## Decision

- `Buy.commission` is an acquisition expense and is added to ACB
  (`R02.ACB.ACQUISITION_COST`).
- `Sell.commission` is an outlay/expense of disposition and reduces the gain or increases
  the loss (`R02.GAIN.DISPOSITION`). It never touches ACB.
- Each commission is counted exactly once. There are no separate expense events in
  v0.1-core.
- The field is required (zero is an explicit value) so a missing commission is not
  silently treated as nil.

## Authority

ITA 54 "adjusted cost base", 53; 40(1)(a)/(b); CRA T4037 — 05 rule 2 ("Acquisition
expenses form part of cost; selling expenses reduce the disposition result. Never deduct
one commission twice.")
