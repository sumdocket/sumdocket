# 0010 — Selling more units than held is an error

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q13
- Kind: engine choice

## Decision

A Sell whose quantity is greater than the units in the taxpayer's pool for that security
at that point in the ordered journal fails with `E.R03.INSUFFICIENT_UNITS`. No partial
result is produced. Short sales are not represented in v0.1-core.

## Rationale

A pool cannot go negative under ITA 47 average cost, and an oversell almost always means
missing history (an unrecorded buy or transfer). Refusing is the "refuse to guess"
principle (04 §2).

## Authority

ITA 47(1) (05 rule 3); 04 §2.
