# 0021 — Cash in lieu of a fractional share

- Status: accepted (PR #2, 2026-11-28); identification of the fraction added the same day
- Plan question: Q8
- Kind: engine choice (allocation method; 05 rule 8 gives no method)

## Decision

Cash received for a fractional entitlement after a split or consolidation is an ordinary
disposition of that fraction:

```
ACB allocated = per-unit ACB after the split × fractional units
              = (fractional units / total entitlement) × pool ACB
proceeds      = cash received
```

**The engine identifies the fraction.** A `fractional_cash` event has no units field. It
disposes of exactly the non-whole part of the taxpayer's pool after the split (for
example ⅓ of 33⅓), which cannot be written in 8 decimals (decision 0015). Brokers pay
fractions per account but a pool spans accounts, so the event is refused if the taxpayer
holds the security in more than one account.

Basis is never deleted (05 rule 8). Because it is an ordinary disposition, everything that
applies to a sale applies to it, including rule 4. A fractional disposition at a loss
therefore needs a registered-repurchase declaration like any loss sale (decision 0009).

## Authority

CRA IT-65 (archived; administrative); 05 rule 8.
