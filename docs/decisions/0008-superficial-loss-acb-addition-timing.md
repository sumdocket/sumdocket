# 0008 — When the 53(1)(f) addition appears in the ledger

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q11
- Kind: engine choice (presentation of a statutory adjustment)

## Decision

The denied superficial loss added under ITA 53(1)(f) appears on the replacement pool as
its own ledger row with reason code `R04.SL.ACB_ADD`, separate from the purchase row.

**Rule: the addition row is dated on the later of the sale date and the repurchase
date** (confirmed 2026-11-28). The denied amount only exists once both facts exist.

- A post-sale repurchase gives the repurchase date; the row immediately follows the
  purchase row.
- A pre-sale purchase in the window gives the sale date; the row immediately follows the
  sale row.
- When several qualifying acquisitions contribute, the latest of their dates and the
  sale date applies.
- When the addition is split between holders (decision 0003), each holder's pool gets
  its own row on that date.

## Authority

ITA 53(1)(f); 05 rule 4.
