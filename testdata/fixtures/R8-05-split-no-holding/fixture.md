as-of: 2025-12-31

# R8-05: a split of a security nobody holds stops the calculation

Rule 8, Splits and consolidations (CRA IT-65, archived; administrative). Decision 0026.

- **05-mech**: a split replaces the units held, with total ACB unchanged.
- **synth**: 100 units bought and all sold before a 2:1 split is recorded.

No units are held on the split date, so the split cannot change anything. A wrong date or
wrong security ID is the likely cause. The engine stops with `E.R08.NO_HOLDING` instead
of dropping the event without a trace.
