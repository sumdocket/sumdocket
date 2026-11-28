# 0022 — Net capital loss balances and opening balances

- Status: accepted (PR #2, 2026-11-28); point 3 refined the same day
- Plan questions: Q9, Q10, Q14
- Kind: engine choice

## Decision

1. **Carried losses are reported, not applied.** The year summary shows the year's net
   gain or net capital loss and the available net-capital-loss balance side by side.
   Applying a loss is the taxpayer's election on the return (Schedule 3; form T1A for
   carry-backs), not a journal fact, so applying it automatically would guess their
   choice. An explicit "apply" event may come in v0.2 if users want summaries with losses
   pre-applied.
2. **An opening pool** (a position held before the journal starts) is an event carrying
   units, ACB, an as-of date and a **required attestation**: free text saying where the
   ACB comes from. 05 rule 2 forbids using unverified broker book value as ACB, and the
   attestation makes that explicit and visible in the ledger.
3. **An opening loss balance** is an event carrying the amount and the year of the loss.
   The amount is the **net capital loss as CRA reports it** on the notice of assessment:
   the allowable figure, already at the loss year's inclusion rate (for example $500 for a
   $1,000 capital loss at one-half). That is the document users have. Since losses are
   reported, not applied (point 1), the summary lists each year's balance as entered and
   never adjusts or sums balances across years with different inclusion rates.
4. **Opening foreign cash** (slice D) is an opening-balance event carrying its CAD cost,
   attested like an opening pool.

## Authority

ITA 111 (05 rule 19); ITA 54, 53 (05 rule 2).
