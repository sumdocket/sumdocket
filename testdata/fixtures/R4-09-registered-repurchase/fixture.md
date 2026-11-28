as-of: 2025-12-31

# R4-09: a registered-plan repurchase denies the loss permanently

Rule 4, Superficial loss (ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f)).
Base case (**synth** except where noted): T1 buys 100 S1 for $1,000 on 2025-01-06 and
sells all 100 for $600 on **2025-06-16**, a $400 loss before rule 4. The window runs
from **2025-05-17 to 2025-07-16**, inclusive. Decisions 0003, 0009.

- **05-mech**: "Registered-plan replacement: must not create usable personal taxable ACB
  or a fictional later deduction"; 05 Part 7 B.
- **synth**: the declaration says 100 units were bought back in a registered plan in the
  window and held at its end.

What to check: min(100, 100, 100) = 100, so the **$400 is denied**, and all of it is
attributable to the registered units, so it is **permanently denied**
(`R04.SL.REGISTERED_PERMANENT`). No ACB is added to any taxable pool, which ends at
0 / $0.
