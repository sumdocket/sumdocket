# 0042 — Wealthsimple activities export

- Status: accepted (PR #7 owner answers, 2026-11-29); point 6 (withholding tax) added after
  the PR #7 review, owner decision the same day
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
   | `Tax` / `NRT` in a foreign currency | `foreign_cash_payment`, with the point 6 note | documented |
   | `Tax` / `NRT` in CAD | skipped and counted, under a code carrying the point 6 foreign-tax-credit note | documented |
   | `MoneyMovement`/* in a foreign currency | flagged (a transfer may be a deposit, a withdrawal or an own-account move, 0034) | — |
   | `CorporateAction`, `LegacyCorporateAction`, `InternalSecurityTransfer` | flagged | documented |
   | anything else | flagged | — |

5. **US-listed securities in a CAD account** are CAD trades of a USD security (0043).
6. **Withholding tax (non-resident tax, `Tax` / `NRT`).**
   - **Gross-dividend assumption.** Wealthsimple reports a dividend and the tax withheld
     from it as separate rows. The importer takes the `Dividend` row as the **gross**
     amount, before tax. Evidence: ombg/portfolio-tracker's synthetic file, built against
     a real export, has separate `Dividend` and `Tax`/`NRT` rows (slice E plan §1.3a).
     If a real export shows the dividend row is already net, this point is re-decided.
   - **In a foreign currency:** a `foreign_cash_payment` out of that currency's pool. The
     tax never reached the account, so without the payment the pool would overstate the
     currency held by the tax, distorting later currency gains and the T1135 cost
     amount. Each such row carries a note stating the gross-dividend assumption and the
     foreign-tax-credit note below, and keeps the "documented, not verified" note.
   - **In CAD:** skipped and counted. It changes no ACB and no cash pool.
   - **Foreign tax credit:** every withholding row says that the withheld foreign tax
     may be claimable as a foreign tax credit on the return and that Sumdocket does not
     compute it.
   - **The payment is an ordinary foreign-currency outflow.** The engine translates it
     at the Bank of Canada rate for its date, disposes of the currency at the pool's
     average CAD cost, and nets any gain or loss into the year's currency summary,
     where the $200 net exclusion applies (decisions 0029, 0033, 0034). Fixture R11-22
     shows this.

## Authority

05 rules 2, 3, 11, Part 7 F; ITA 39(1.1), 39(2); decisions 0007, 0029, 0033, 0034, 0040, 0041,
0043.
