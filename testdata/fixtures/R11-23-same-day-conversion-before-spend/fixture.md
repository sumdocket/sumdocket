as-of: 2025-12-31
rates: rates.json

# R11-23: foreign cash that arrives on the day it is spent counts first

Rule 11; ITA 54 ("adjusted cost base"), 261(2)(b). Decisions 0007, 0027, 0034, 0050.

- **05-mech**: foreign cash has its own ACB, acquired before it can be spent.
- **synth**: the same US$1,000 bought for C$1,370 as R11-14, but on 2025-02-10, the day of
  the purchase it paid for, and entered in the journal after that purchase (seq 6 after
  seq 5), as when a broker converts on purchase day and the conversion is added later.
  The rate on 2025-02-10 is 1.3900.

What to check: the cash rows run the conversion (seq 6) before the buy (seq 5), because
an arrival of foreign cash comes before the other events of its day (decision 0050); in
journal order alone (decision 0007) the buy would be refused with
`E.R11.INSUFFICIENT_CASH`. The numbers are R11-14's: the conversion costs **$1,370**,
spending the US$1,000 has proceeds of **$1,390** (1,000 × 1.39), a currency gain of
**$20**, and the shares' ACB is **$1,390**.
