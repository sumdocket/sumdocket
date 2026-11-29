# 0042 — Wealthsimple activities export

- Status: accepted (PR #7 owner answers, 2026-11-29)
- Plan questions: slice E Q1, Q3, Q3a
- Kind: engine choice (format, from evidence)

## Evidence

Slice E plan §1.2, §1.3, §1.3a: a user's real header (Portfolio Performance forum),
anonymized fixtures (davidhayesbc/finance, Apache-2.0), vendor notes (mycostbase.ca,
tickerscribe.com), and ombg/portfolio-tracker PR #51, whose description shapes were
checked against a real export (facts only).

## Decision

1. **Three header layouts**, matched exactly after removing a UTF-8 BOM:
   - original: `transaction_date,settlement_date,account_id,account_type,activity_type,activity_sub_type,direction,symbol,name,currency,quantity,unit_price,commission,net_cash_amount`;
   - `effective_at` in place of `transaction_date`;
   - latest: `effective_date,effective_time,settlement_date,account_id,` then optionally
     `account_name,`, then `account_type,activity_type,activity_sub_type,description,direction,symbol,name,currency,quantity,unit_price,commission,net_cash_amount`.

   A trailing line starting `As of` is a footer, not a row.
2. **Trade date (Q3, Q3a).** Original layout: `transaction_date`. `effective_at`
   layout: its date part. Latest layout: the `executed at YYYY-MM-DD` date in the
   description when present, otherwise `effective_date`; when they differ the report
   notes it (evidence: "executed at" is the effective date or one day later). The
   settlement-gap flag of 0041 point 3 applies.
3. **Amounts.** Side comes from `activity_sub_type`, never `direction`. Buy cost =
   |`net_cash_amount`| − `commission`; sell proceeds = `net_cash_amount` + `commission`
   (commission blank means 0). `unit_price` is informational. The same sign checks as
   0041 point 4 apply (buy: net < 0; sell: net > 0).
4. **Activity mapping:**

   | `activity_type` / `activity_sub_type` | Result | Verified? |
   |---|---|---|
   | `Trade` / `BUY` | `buy` | anonymized fixture |
   | `Trade` / `SELL` | `sell` | documented |
   | `MoneyMovement`/*, `BonusPayment`/*, `AdministrativePayment`/*, `Interest`/*, `Fee`/* in CAD | skipped and counted | anonymized fixture + documented |
   | `Dividend`/* in CAD | skipped | anonymized fixture |
   | `Dividend`/* in a foreign currency | `foreign_cash_receipt` on the "received on" date if present, else the row date | documented |
   | `Tax` / `NRT` in a foreign currency | `foreign_cash_payment` | documented |
   | `MoneyMovement`/* in a foreign currency | flagged (a transfer may be a deposit, a withdrawal or an own-account move, 0034) | — |
   | `CorporateAction`, `LegacyCorporateAction`, `InternalSecurityTransfer` | flagged | documented |
   | anything else | flagged | — |

5. **US-listed securities in a CAD account** are CAD trades of a USD security (0043).

## Authority

05 rules 2, 3, 11, Part 7 F; decisions 0007, 0033, 0034, 0040, 0041, 0043.
