# 0002 — Minimal declared spouse instead of the full affiliate graph

- Status: accepted (PR #1, 2026-11-28)
- Plan questions: Q4, Q5
- Kind: engine choice (scope limit), standing in for a statutory test

## Decision

v0.1-core supports a second taxpayer declared as the first taxpayer's spouse or
common-law partner, using one `spouse_of` declaration on the taxpayer definition event.
A declared spouse is treated as an affiliated person for rule 4 only. The declaration has
no start or end date.

Each taxpayer keeps their own capital pools (05 rule 3: "Separate owners stay separate").

## Rationale

05 rule 4's own worked example has an affiliate (spouse) repurchase, so a self-only
v0.1 could not encode it (fixtures R3-03 and R4-02). The full ITA 251.1 affiliate graph
(corporations, partnerships, trusts; 05 rule 5) is out of scope for v0.1-core.

ITA 251.1(1)(a) makes an individual and their spouse or common-law partner affiliated
persons. 05 rule 5: a spouse buying replacements is affiliated; an adult child is not
affiliated by parent/child relationship alone.

## Known limitations

- **Separation / relationship dates.** The declaration has no start or end date, so a
  spouse is treated as affiliated for every event in the journal. A marriage, separation
  or divorce during a superficial-loss window is not modelled; results in that case may be
  wrong. To be resolved with the full rule 5 implementation.
- No other affiliates: corporations, partnerships and trusts controlled by the taxpayer
  are not recognised. Adult children are never affiliates (consistent with 05 rule 5).

## Authority

ITA 251.1(1)(a), https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-251.1.html
(05 rule 5).
