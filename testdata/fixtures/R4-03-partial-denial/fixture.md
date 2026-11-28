as-of: 2025-12-31

# R4-03: a partial repurchase denies part of the loss

Rule 4, Superficial loss (ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f)).
Base case (**synth** except where noted): T1 buys 100 S1 for $1,000 on 2025-01-06 and
sells all 100 for $600 on **2025-06-16**, a $400 loss before rule 4. The window runs
from **2025-05-17 to 2025-07-16**, inclusive.

- **05-ex**: "sell 100 at $400 total loss; acquire/retain only 40: denied $160, otherwise
  available loss $240".
- **synth**: the repurchase (40 units for $240 on 2025-06-25, held past the window).

What to check: min(sold 100, acquired 40, held at end 40) = 40, so the denial is
$400 × 40 / 100 = **$160** and the allowed loss is **$240**. The proration follows the
average-loss method of archived CRA IT-456R para 12. That is administrative practice,
not statute, and is labelled `R04.SL.PARTIAL` (decision 0003). The pool is 40 / $240 +
$160 = **$400**.
