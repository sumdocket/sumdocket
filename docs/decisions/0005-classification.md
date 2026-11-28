# 0005 — Capital/business classification input

- Status: accepted (PR #1, 2026-11-28); points 5 and 6 refined the same day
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
5. A security's classification applies to **every taxpayer** who trades it, including a
   declared spouse. A taxpayer whose treatment differs uses per-event overrides.
6. `Classify` events have no date (decision 0007 treats them as definitions), so the
   engine cannot place a classification change in time relative to trades. If a
   security's active `Classify` events disagree and the security has **any** trade in the
   journal, the computation stops with `E.R01.CLASSIFICATION_CHANGE`. Repeating the same
   classification is not a disagreement. A wrong classification is corrected by reversing
   the `Classify` event and appending a new one (decision 0014), which reclassifies the
   whole history.

## Known limitation

v0.1-core cannot represent a classification that genuinely changes partway through a
security's history (for example, from capital to business account while units are held),
and how such a change affects an existing pool is not specified. The engine refuses
rather than guessing (point 6). Per-event overrides cover mixed histories in the
meantime. To be revisited, possibly with a dated classification event, when 05 or a
professional review settles the treatment.

## Authority

ITA 39(1), 39(4)–(6), 9 — 05 rule 1 ("classification ... require[s] user inputs — the
engine must not infer classification solely from trade frequency"); 05 Part 7 A.
