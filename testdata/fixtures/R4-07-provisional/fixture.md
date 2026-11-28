as-of: 2025-07-01

# R4-07: an open window makes the result provisional

Rule 4, Superficial loss (ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f)).
Base case (**synth** except where noted): T1 buys 100 S1 for $1,000 on 2025-01-06 and
sells all 100 for $600 on **2025-06-16**, a $400 loss before rule 4. The window runs
from **2025-05-17 to 2025-07-16**, inclusive. Same events as R4-01, computed **as of 2025-07-01**, while the window is still
open. Decision 0004.

- **05-mech**: "finalize only after the forward window closes".
- **synth**: as R4-01.

What to check: the denial is computed from the events known on 2025-07-01, so the
repurchase on 2025-06-25 counts: **$400 denied**, pool 100 / $1,100, the same figures as
R4-01. The sale and the addition row are `provisional`, with `R04.SL.PROVISIONAL`; the
repurchase row is final because its own figures do not depend on the window. Later
events could still change the result, for example selling the repurchased units before
2025-07-16.
