# 0005 — Capital/business classification input

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q8
- Kind: the law requires facts (statute); the input shape is an engine choice

## Decision

1. Classification (capital or business) is declared **per security** by a `Classify`
   event, with an optional **per-event override** on an individual Buy or Sell.
2. A Buy or Sell with no applicable classification is always an error:
   `E.R01.MISSING_CLASSIFICATION`. There is no default.
3. The engine never infers classification from trade frequency, holding period or
   anything else.
4. Business-classified events are kept out of the capital ledger and listed as excluded
   with `R01.CLASS.BUSINESS_EXCLUDED`. v0.1-core computes no business income.

5. A `Classify` event that **changes** a security's classification while any taxpayer
   holds units of it (non-zero pool) is rejected with `E.R01.CLASSIFICATION_CHANGE`
   (confirmed 2026-11-28). Setting the same classification again is not a change.

## Known limitation

How a classification change in the middle of a security's history affects an existing
pool (for example, a change from capital to business account while units are held) is not
specified. v0.1-core refuses that case rather than guessing. A change is accepted only
when no units are held. This will be revisited when 05 or a professional review settles
the treatment.

## Authority

ITA 39(1), 39(4)–(6), 9 — 05 rule 1 ("classification ... require[s] user inputs — the
engine must not infer classification solely from trade frequency"); 05 Part 7 A.
