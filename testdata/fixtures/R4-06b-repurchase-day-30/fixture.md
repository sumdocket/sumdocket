as-of: 2025-12-31

# R4-06(b): a repurchase on day 30 counts

Rule 4, Superficial loss (ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f)).
Base case (**synth** except where noted): T1 buys 100 S1 for $1,000 on 2025-01-06 and
sells all 100 for $600 on **2025-06-16**, a $400 loss before rule 4. The window runs
from **2025-05-17 to 2025-07-16**, inclusive.

- **05-mech**: the window is inclusive at both ends.
- **synth**: T1 buys 100 back for $700 on **2025-07-16**, day +30, and holds them.

The result is the same as R4-01, with the addition dated 2025-07-16: **$400 denied**,
pool 100 / **$1,100**.
