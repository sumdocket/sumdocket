# 0003 — Superficial-loss partial denial and allocation among holders

- Status: accepted (PR #1, 2026-11-28); interpretation of the middle term confirmed
  2026-11-28
- Plan question: Q6
- Kind: **administrative practice**, not statute. Reason code `R04.SL.PARTIAL` carries
  this label in its output.

## Decision

For a loss disposition of `sold` units of a security by a taxpayer, with the
superficial-loss window running from 30 days before to 30 days after the sale date,
inclusive:

```
acquired = units of identical property acquired in the window
           by the taxpayer and the affiliated persons in scope (decision 0002)
held_end = units of identical property (or substituted property) owned
           at the end of the window by the same persons
reacq    = min(sold, acquired, held_end)

denied   = loss × reacq / sold
allowed  = loss − denied
```

`denied` is added to the ACB of the substituted property under ITA 53(1)(f). When more
than one person (the taxpayer and a declared spouse) holds substituted property at window
end, the addition is split between them in proportion to the units each holds at window
end.

If `reacq = 0` there is no superficial loss. If `reacq = sold` the whole loss is denied
(`R04.SL.DENIED`); otherwise the partial denial carries both `R04.SL.DENIED` and
`R04.SL.PARTIAL`.

## Source verification

The statute (ITA 54, "superficial loss") gives the two tests (acquisition in the window;
ownership at window end) but no algorithm for partial reacquisitions or for allocation
among several holders (05 Part 7 B). The method above follows archived CRA
Interpretation Bulletin **IT-456R, "Capital Property — Some Adjustments to Cost Base",
dated July 9, 1990, paragraph 12** (05 rule 4: "Archived IT-456R para 12 supports
partial treatment and allocation among holders").

Checked against the bulletin text on 2026-11-28. In summary, paragraph 12:

- deals with identical properties bought and sold where some remain on hand at the end
  of the period;
- limits the superficial loss to the number of properties considered reacquired, and
  gives an example where a taxpayer holds 50 identical properties, sells 20 at a loss and
  reacquires 15 in the period (45 on hand at the end), so the superficial loss is limited
  to the 15;
- describes a CRA practice of accepting either the actual loss on any 15 of the 20 items
  sold, or the **average loss per item multiplied by 15**;
- where the taxpayer and other persons are involved, first determines the superficial
  loss as if they were one person, then prorates it according to the substituted property
  each holds at the end of the period.

**Result of the check: the formula matches the bulletin.** It was checked against
paragraph 12's average-loss method and its 50/20/15/45 example, and gives the same
answer:

- Bulletin example: `min(sold 20, acquired 15, held_end 45) = 15`; denied = loss × 15/20.
  That is the bulletin's average-loss option.
- 05 rule 4 example: `min(100, 40, 40) = 40`; denied = $400 × 40/100 = **$160**,
  allowed $240.
- R4-06(a): `min(100, 100, 100) = 100`; denied = full $150.
- Under ITA 47 pooling (decision 0001) every unit in a disposition has the same ACB and
  the same proceeds, so the bulletin's "actual loss on any N items" option gives the same
  number as the average-loss option. The engine implements only the average-loss form.

**Source text.** By product decision, this record keeps a summary plus the citation and
does not reproduce the bulletin's Crown-copyright text. Read the exact wording at the
canonical source:

https://www.canada.ca/en/revenue-agency/services/forms-publications/publications/it456r/archived-capital-property-some-adjustments-cost-base.html

## Caveats

- IT-456R is **archived**. It predates the current "affiliated persons" wording (the
  bulletin refers to spouses and controlled corporations, and to the old paragraph
  numbering of s.54). It never overrides current statutory wording (05 as-of note).
- The output labels this as administrative practice. It must never be described as
  statutory law (05 Part 7 B: "do not label a generalized matching formula statutory
  law").

## Interpretation of "acquired in the window and still held" (confirmed)

The PR answer phrases the middle term as "units acquired in the window and still held at
window end". Units in an ITA 47 pool are fungible, so the engine cannot tell *which*
units are still held. Confirmed by the product owner (2026-11-28): the phrase means
`min(units acquired in the window, units held at window end)`, as in the formula above.
This matches the bulletin's own 50/20/15/45 example, and every R4 fixture expectation in
the plan is unchanged under it.

## Authority

- ITA 54 "superficial loss"; ITA 40(2)(g)(i); ITA 53(1)(f) —
  https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-54.html
- CRA IT-456R (archived), para 12 — URL above.
