as-of: 2025-12-31
rates: a.json
rates: b.json

# R11-07: two rates files that disagree stop the calculation

Slice D plan §1.3; decision 0031.

- **synth**: two FXUSDCAD files that agree on 2025-02-06 and give different rates for
  2025-02-07 (1.4300 and 1.4310).

Published Bank rates do not change, so two files disagreeing means one has been edited or
is from another source. The engine stops with **E.R11.RATE_CONFLICT**, naming both files
and both values, and never picks one.
