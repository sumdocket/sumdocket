as-of: 2025-12-31
rates: rates.json

# R11-04: a trade after the rates file's last day stops the calculation

Rule 11; slice D plan §1.4; decisions 0024, 0031.

- **synth**: rates up to Friday 2025-02-07; a US$100 purchase on Monday 2025-02-10.

The file cannot show whether a rate was published on 2025-02-10 (the Bank publishes
each business day by 16:30 ET), so the engine stops with **E.R11.RATE_NOT_COVERED**
rather than use Friday's rate. The fix is a newer file (`sumdocket rates fetch`).
