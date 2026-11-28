as-of: 2025-12-31

# R4-04: a repurchase on day 31 is outside the window

Rule 4, Superficial loss (ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f)).
Base case (**synth** except where noted): T1 buys 100 S1 for $1,000 on 2025-01-06 and
sells all 100 for $600 on **2025-06-16**, a $400 loss before rule 4. The window runs
from **2025-05-17 to 2025-07-16**, inclusive.

- **05-mech**: the window is sale date ±30 days, inclusive.
- **synth**: T1 buys 100 back for $700 on 2025-07-17, day +31.

Test (a) fails, so the whole **$400 loss is allowed**. The pool is 100 / $700, with no
addition.
