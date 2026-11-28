as-of: 2025-12-31

# R4-01: repurchase in the window denies the whole loss

Rule 4, Superficial loss (ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f)).
Base case (**synth** except where noted): T1 buys 100 S1 for $1,000 on 2025-01-06 and
sells all 100 for $600 on **2025-06-16**, a $400 loss before rule 4. The window runs
from **2025-05-17 to 2025-07-16**, inclusive.

- **05-mech**: both tests: an acquisition in the window and ownership at its end. 05's
  example uses an affiliate; this is the same case with the taxpayer repurchasing.
- **synth**: T1 buys 100 back for $700 on 2025-06-25 and holds them past 2025-07-16. The
  sale carries a declaration of no registered repurchase (decision 0009).

What to check: min(sold 100, acquired 100, held at end 100) = 100, so the whole **$400 is
denied** and the allowed loss is $0. The denied $400 is added to the repurchased units
under 53(1)(f), on the repurchase date in its own row (decision 0008). The pool is
100 units / $700 + $400 = **$1,100**.
