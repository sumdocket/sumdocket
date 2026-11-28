as-of: 2025-12-31
rates: rates.json

# R11-13: a USD return of capital is translated on its payment date

Rule 6 (05: "Convert foreign-currency adjustments at the applicable distribution-date rate,
not the original purchase rate"); rule 11. Decision 0033.

- **05-mech**: each foreign amount at its own date's rate.
- **synth**: 10 units bought for US$100 on 2025-01-06 at 1.4300 (ACB $143), paid from
  US$1,000 of opening cash costing $1,300. A return of capital of US$1 a unit, record date
  2025-03-31 (rate 1.3500), paid 2025-04-15 (rate 1.4500). The fixture assumes a genuine
  return of capital for Canadian tax, which the user attests by entering it as one
  (decision 0033 point 4).

What to check:

- The ACB falls by **$14.50** (US$10 x 1.45, the payment-date rate), not $13.50 (the
  record-date rate) and not $14.30 (the purchase rate). The row is dated on the record
  date, which still sets the order and the units (decision 0020); its `fx` block shows
  `leg_date` 2025-04-15 and cites R11.FX.ROC_DATE_LIMITATION.
- The US$10 paid out is acquired into the cash pool at **$14.50**. Paying for the shares
  disposed of US$100 that cost $130 for $143: a currency gain of **$13**.
