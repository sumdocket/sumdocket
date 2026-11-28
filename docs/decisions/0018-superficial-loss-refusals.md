# 0018 — Superficial loss: overlapping windows and business-classified units

- Status: accepted (PR #1 conversation, 2026-11-28)
- Kind: engine choice (refusal), pending professional review

## Decision

1. **Overlapping windows.** If an acquisition of identical property would count toward
   the denial of more than one loss sale (of the same security, by the taxpayer or a
   declared spouse), the computation stops with `E.R04.OVERLAPPING_WINDOWS`. Decision
   0003's formula, following IT-456R para 12, covers several *holders* of substituted
   property but not several *sales* drawing on the same acquisition. Counting the
   acquisition for each sale could deny more in total than was reacquired, and choosing
   which sale claims it would be an unsourced allocation.
2. **Business-classified units.** For a capital loss sale, the computation stops with
   `E.R04.MIXED_CLASSIFICATION` if the taxpayer or a declared spouse either
   - acquires the same security in the superficial-loss window in a business-classified
     trade, or
   - holds business-classified units of the security at the end of the window.

   Whether units held on business account count as identical property for a capital
   loss is not settled by 05.

## Notes

- Each refusal names the sales and events involved, so the user can see the overlap.
- An acquisition only "counts toward" a sale if that sale ends up with a denial. A sale
  whose test (b) fails (nothing held at window end) claims nothing.
- None of the plan's 05-derived fixtures overlap or mix classifications. Fixtures R4-12
  and R4-13 exercise these refusals.

## Authority

ITA 54 "superficial loss"; CRA IT-456R para 12 (archived); 05 rule 4 and Part 7 B.
