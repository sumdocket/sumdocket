as-of: 2025-12-31

# R4-06(a): a purchase 30 days before the sale counts

Rule 4 (ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f)). Decisions 0003, 0008.

- **05-mech**: "pre-sale purchases ... count"; the window is inclusive.
- **synth**: T1 buys 100 for $1,000 on 2025-01-06 and 100 more for $500 on **2025-05-17**
  (day −30), then sells 100 for $600 on 2025-06-16 and keeps the other 100.

What to check: the pool before the sale is 200 / $1,500, so the sale allocates $750, a
$150 loss. min(sold 100, acquired in window 100, held at end 100) = 100, so the **full $150
is denied**. The qualifying purchase came first, so the addition row is dated on the sale
date, the later of the two (decision 0008): 100 / $750 + $150 = **$900**.
