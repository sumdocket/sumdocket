as-of: 2025-12-31

# R6-05: a return of capital with no units held stops the calculation

Rule 6, Return of capital (ITA 53(2)(h)(i.1), 40(3), 53(1)(a), 54; CRA "Tax treatment of
mutual funds"). Decision 0020: entered per unit, applied to the units held on the record
date.

- **05-mech**: "allocate to the actual fund/security/class and owner".
- **synth**: a return of capital on S1 when nobody holds any.

The engine stops with `E.R06.NO_HOLDING` instead of guessing whose holding it belongs to.
