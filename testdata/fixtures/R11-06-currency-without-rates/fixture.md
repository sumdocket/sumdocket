as-of: 2025-12-31
rates: rates.json

# R11-06: a trade in a currency the rates files do not cover stops the calculation

Rule 11; slice D plan §1.4; decision 0031.

- **synth**: a purchase in EUR, with a rates file that has only FXUSDCAD.

The engine stops with **E.R11.SERIES_MISSING** instead of translating at some default.
