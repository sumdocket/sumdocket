as-of: 2025-12-31

# R4-10: a loss sale without a declaration stops the calculation

Rule 4, Superficial loss (ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f)).
Base case (**synth** except where noted): T1 buys 100 S1 for $1,000 on 2025-01-06 and
sells all 100 for $600 on **2025-06-16**, a $400 loss before rule 4. The window runs
from **2025-05-17 to 2025-07-16**, inclusive. Decision 0009.

- **05-mech**: the engine cannot see registered accounts, so it must not assume there was
  no registered repurchase.
- **synth**: the base case with no `registered_repurchase_declaration`.

The engine stops with `E.R04.DECLARATION_MISSING`.
