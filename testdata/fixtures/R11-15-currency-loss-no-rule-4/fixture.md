as-of: 2025-12-31
rates: rates.json

# R11-15: a currency loss is not tested for superficial loss

Rule 11 (ITA 39(2)); rule 4 deliberately not applied. Decision 0028 (known limitation).

- **05-mech**: foreign cash is property; a disposition of it can realize a loss.
- **synth**: US$1,000 of opening cash at a CAD cost of $1,400, paid out on 2025-03-03 at
  1.3000, then US$1,000 bought back for C$1,310 on 2025-03-10 and still held at the end
  of the window.

What to check: the payment realizes a **$100 loss** (1,300 − 1,400), allowed in full even
though identical property was acquired within 30 days and held, and the row cites
`R11.CASH.RULE4_NOT_APPLIED`. CRA's interpretations disagree on whether the stop-loss
rules reach cash, so this is a documented limitation, not settled law.
