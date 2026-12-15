# 0007 — Trade date for recognition; same-day tie-break

- Status: accepted (PR #1, 2026-11-28). Point 3 amended by [0050](0050-same-day-foreign-cash-arrivals.md): on one date, arrivals of foreign cash come first.
- Plan question: Q10
- Kind: **engine choice, not law** (05 Part 7 F: "inspected sources do not settle every
  instrument's recognition date")

## Decision

1. **Trade date** drives event recognition: pool ordering, which rule pack applies, and
   the superficial-loss window.
2. **Settlement date** is stored on every Buy and Sell (05 Part 7 F: preserve dates
   separately) but is not used in any calculation in v0.1-core.
3. Events with the same trade date are ordered by **journal sequence number**, except that
   arrivals of foreign cash come first ([0050](0050-same-day-foreign-cash-arrivals.md)).
4. Definition events (taxpayer, account, security, classification) are not ordered by
   date. They must appear in the journal before the first event that refers to them;
   otherwise the reference is an error (`E.JOURNAL.BAD_REFERENCE`).

## Caveat

Both choices are conventions the engine needs to be deterministic. They are recorded
here so users can see them and challenge them; they are not presented as statutory rules.

## Authority

05 Part 7 F; 05 rule 20 (T5008 box 14 uses settlement date and is not authoritative for
disposition timing).
