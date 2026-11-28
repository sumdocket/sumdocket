as-of: 2025-12-31
rates: rates.json

# R11-14: USD bought at a broker costs the CAD actually paid

Rule 11; ITA 54 ("adjusted cost base"), 261(2)(b). Decision 0027.

- **05-mech**: foreign cash has its own ACB.
- **synth**: US$1,000 bought for C$1,370 on 2025-02-03, spent on 2025-02-10 when the
  rate is 1.3900.

What to check: the conversion row has cost **$1,370**, no `fx` block (no rate is used) and
`R11.CASH.ACTUAL_CAD`. Spending the US$1,000 has proceeds of **$1,390** (1,000 × 1.39)
against that cost: a currency gain of **$20**. The rates file has no 2025-02-03 rate at
all, which shows the conversion does not need one.
