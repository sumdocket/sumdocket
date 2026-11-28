as-of: 2025-12-31
summary: T1 2025

# R13-03: a cost amount of $250,000 requires Part B

Rule 13; CRA's Form T1135 wording: Part B applies to "a total cost of $250,000 or more" at
any time in the year; below that, Part A or Part B. Decision 0030.

- **05-mech**: "reaching $250,000 requires detailed Part B."
- **synth**: S1, attested as specified foreign property, carried in at an ACB of exactly
  $250,000.

What to check: `part` is **"B required"**, with R13.T1135.REQUIRED and
R13.T1135.PART_B_REQUIRED. (At $249,999.99 it would be "A or B"; the engine test covers
that case.)
