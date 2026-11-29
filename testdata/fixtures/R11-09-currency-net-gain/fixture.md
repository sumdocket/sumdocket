as-of: 2025-12-31
summary: T1 2025

# R11-09: currency gains and losses are netted, and only the excess over $200 is reported

Rule 11 (ITA 39(2), 39(1.1); CRA T4037 "Foreign currencies"). Decisions 0027, 0029, 0036.

- **05-ex**: "currency gains $350, losses $50: net $300, reportable currency gain $100
  before inclusion."
- **synth**: US$1,000 of opening cash at a CAD cost of $1,300, converted in two halves:
  US$500 for C$1,000 (cost $650, gain $350) and US$500 for C$600 (cost $650, loss $50).
  CAD conversions use the actual CAD, so the fixture needs no rates file.

What to check:

- `currency`: proceeds **$1,600**, gains **$350**, losses **-$50**, net **$300**,
  excluded **$200**, reportable **$100**.
- `net_gain_or_loss` **$100** and `taxable_capital_gain` **$50** at one-half.
- Schedule 3 for 2025: lines 13199/13200 are **0** (no shares), and line 6 has
  **15199 = $1,600** (the year's actual currency proceeds) and **15300 = $100**.

T1135: the USD sits in A1, attested as in Canada (`location: canada`), so the cost amount of
specified foreign property is **$0** all year and the form is **not required** (decision 0038).
