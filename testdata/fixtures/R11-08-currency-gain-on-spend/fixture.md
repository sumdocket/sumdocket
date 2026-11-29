as-of: 2025-12-31
rates: rates.json

# R11-08: paying for a USD purchase realizes a currency gain

Rule 11 (ITA 39(2); 05 rule 11 design fact 2: "paying USD for shares disposes of USD").
Decision 0034.

- **05-mech**: foreign cash is property with its own ACB; spending it is a disposition.
- **05-ex**: the purchase itself, US$1,000 + US$10 at 1.30 (ACB $1,313).
- **synth**: US$1,010 of opening cash at a CAD cost of $1,262.50 (as if bought at 1.25).

What to check: the USD paid has proceeds of **$1,313** (its CAD value on the trade date)
and an allocated cost of **$1,262.50**, a currency gain of **$50.50**. The shares' ACB is
still **$1,313**: the currency gain does not change the cost of the shares.
