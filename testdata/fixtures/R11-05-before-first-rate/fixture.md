as-of: 2025-12-31
rates: rates.json

# R11-05: a trade before the rates file's first day stops the calculation

Rule 11; slice D plan §1.4; decision 0024.

- **synth**: rates from 2025-02-07; a US$100 purchase on 2025-02-06.

There is no earlier observation to be the closest preceding day, so the engine stops with
**E.R11.RATE_NOT_COVERED**.
