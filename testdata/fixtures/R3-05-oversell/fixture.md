as-of: 2025-12-31

# R3-05: selling more than the pool holds stops the calculation

Rule 3 (ITA 47(1)). Decision 0010.

- **05-mech**: implied by ITA 47 pooling; a pool cannot go below zero.
- **synth**: buy 100, then sell 150.

The engine stops with `E.R03.INSUFFICIENT_UNITS`. An oversell almost always means missing
history (an unrecorded buy or transfer), so the engine refuses rather than guess.
