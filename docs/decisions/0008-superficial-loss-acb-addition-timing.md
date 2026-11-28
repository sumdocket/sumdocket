# 0008 — When the 53(1)(f) addition appears in the ledger

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q11
- Kind: engine choice (presentation of a statutory adjustment)

## Decision

The denied superficial loss added under ITA 53(1)(f) appears on the replacement pool **at
the repurchase date**, as its own ledger row with reason code `R04.SL.ACB_ADD`, separate
from the purchase row.

- If the repurchase comes after the sale, the addition row has the repurchase's trade
  date and immediately follows it.
- If the qualifying acquisition came **before** the sale (pre-sale purchase in the
  window), the units are already in the pool at the sale date. The addition row is dated
  on the sale date, immediately after the sale row. *(Implementation note for T13: the
  PR answer covers the repurchase case; this pre-sale case is the only date on which the
  addition can be recorded without rewriting earlier rows, and will be confirmed in the
  T13 review.)*
- When the addition is split between holders (decision 0003), each holder's pool gets
  its own row.

## Authority

ITA 53(1)(f); 05 rule 4.
