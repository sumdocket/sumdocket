as-of: 2025-12-31
rates: rates.json
summary: T1 2025

# R11-22: tax withheld from a USD dividend is an ordinary USD outflow

Rule 11, Foreign-currency securities and cash (ITA 261(2), 39(2), 39(1.1)). Decisions
0029, 0033, 0034, 0042 point 6.

- **synth**: all values. US$100 of opening cash at a CAD cost of $130 (1.30); a US$25
  dividend received gross and US$5 of non-resident tax paid out the same day, at 1.40.

What to check:

- The dividend acquires US$25 at **$35** (25 × 1.40): pool US$125, cost **$165**.
- The tax payment disposes of US$5 like any other USD outflow: proceeds **$7.00**
  (5 × 1.40), cost allocated **$6.60** (165 × 5/125), currency gain **$0.40**, with the
  translation recorded on the ledger row.
- The year's currency summary nets it: net **$0.40**, all within the $200 exclusion, so
  reportable **$0**.
- The ledger golden `cmd/sumdocket/testdata/r11-22.golden` asserts that the payment row
  records the rate it used (`USD 1.4 on 2025-04-15`) and the rates file's SHA-256.
