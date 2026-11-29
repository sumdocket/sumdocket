as-of: 2025-12-31

# R11-21: a USD-listed security bought and sold in Canadian dollars

Rule 11, Foreign-currency securities and cash. Decision 0043 (integrated conversion;
pending confirmation by a Canadian tax specialist).

- **synth**: all values. A broker converts as part of each trade and reports CAD only,
  as Wealthsimple does for US-listed securities in a CAD account (slice E plan §1.2).
  The CAD amounts already include the broker's conversion spread.

What to check:

- No rates file is given, and none is needed: no exchange rate is applied.
- The buy: ACB **$1,391.55**, the CAD actually paid.
- The sale of 4 of 10 units: proceeds **$620.40**, ACB allocated **$556.62**
  (1,391.55 × 4/10), gain **$63.78**. ACB left **$834.93** on 6 units.
- Both rows carry `R11.FX.INTEGRATED_CONVERSION` and have no `fx` block.
- No foreign cash pool appears: no USD was held or moved.
