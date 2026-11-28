as-of: 2025-12-31
rates: rates.json

# R11-18: a foreign return of capital without a payment date is refused

Decision 0033.

- **synth**: a USD return of capital entered with a record date but no `payment_date`.

Its exchange rate is taken on the payment date, so the event file refuses the event with
**E.EVENT.INVALID** before the engine sees it. A CAD return of capital needs no payment
date.
