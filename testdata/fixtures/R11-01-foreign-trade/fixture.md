as-of: 2025-12-31
rates: rates.json

# R11-01: a USD trade, each leg at its own date's rate

Rule 11, Foreign-currency securities and cash (ITA 261(1)/(2); CRA Folio S5-F4-C1;
T4037). Decisions 0024, 0031, 0033, 0034.

- **05-ex**: "buy US$1,000 + US$10 commission at 1.30 gives ACB $1,313. Sell US$1,200 less
  US$10 commission at 1.40: proceeds $1,680, selling expense $14, gain $353."
- **synth**: the dates; the rates file (1.3000 and 1.4000 in the Valet layout); and US$1,010
  of opening cash at a CAD cost of $1,313, so that paying for the purchase shows no
  currency gain and the example's figures stand alone.

What to check:

- The shares: ACB **$1,313** (1,010 × 1.30); proceeds **$1,680** (1,200 × 1.40), expense
  **$14** (10 × 1.40), gain **$353**. Each translated row has an `fx` block with the
  rate, its date, and the rates file's name and SHA-256.
- The cash: paying US$1,010 disposes of the whole USD pool for $1,313, its exact cost, so
  the currency gain is **$0**. The sale leaves **US$1,190** (1,200 − 10) in the account,
  acquired at **$1,666** (1,190 × 1.40).
