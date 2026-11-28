as-of: 2025-12-31

# R2-04: an opening position after other activity stops the calculation

Decision 0022.

- **synth**: a buy on 2025-01-06, then an "opening" position dated 2025-02-01 for the same
  taxpayer and security.

An opening position describes what was held before the journal starts, so it must come
before any other activity in that pool. The engine stops with
`E.R03.OPENING_NOT_FIRST`.
