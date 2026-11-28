as-of: 2025-12-31

# R4-13: a business-classified repurchase in the window stops the calculation

Rule 4, Superficial loss (ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f)).
Base case (**synth** except where noted): T1 buys 100 S1 for $1,000 on 2025-01-06 and
sells all 100 for $600 on **2025-06-16**, a $400 loss before rule 4. The window runs
from **2025-05-17 to 2025-07-16**, inclusive. Decision 0018.

- **05-mech**: 05 does not settle whether units held on business account count as
  identical property for a capital loss.
- **synth**: T1 buys 100 back on 2025-06-25 with a per-event `business` override.

The engine stops with `E.R04.MIXED_CLASSIFICATION`.
