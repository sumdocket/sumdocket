as-of: 2025-12-31
rates: rates.json

# R11-12: paying with foreign cash the taxpayer does not hold stops the calculation

Rule 11 (05 rule 11 design fact 2). Decision 0034; refusal like an oversell (decision 0010).

- **05-mech**: paying USD for shares disposes of USD, so the USD must be there.
- **synth**: a USD purchase with no opening cash, conversion or receipt before it.

The engine stops with `E.R11.INSUFFICIENT_CASH`, naming the purchase, instead of inventing
the cash or its cost.
