as-of: 2025-12-31

# R8-03: cash for a fractional share is a disposition of the fraction

Rule 8, Splits and consolidations (CRA IT-65, archived; administrative). Decision 0021.

- **05-mech**: "Cash for a fractional entitlement requires separate disposition analysis
  - never delete basis."
- **synth**: 100 shares for $1,000; a 1:3 consolidation leaves 33⅓ shares; $12 is paid
  for the ⅓ share on 2025-03-10.

What to check: the `fractional_cash` event has no units field; the engine disposes of
exactly the ⅓ share, which cannot be written as an 8-place decimal. ACB allocated =
(⅓ ÷ 33⅓) × $1,000 = **$10**, so the gain is $12 − $10 = **$2**. The pool is left at
**33 / $990**. No basis disappears.
