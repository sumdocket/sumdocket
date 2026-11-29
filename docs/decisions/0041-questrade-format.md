# 0041 — Questrade activity export

- Status: accepted (PR #7 owner answers, 2026-11-29)
- Plan questions: slice E Q2, Q3, Q6, Q13
- Kind: engine choice (format, from evidence)

## Evidence

Format facts and their sources are listed in the slice E plan §1.1, §1.3 and §1.3a:
tsiemens/acb (MIT), an export-derived sample (no licence; used as a private reference,
never committed), the ombg/portfolio-tracker and steveseguin/finmgr parsers (facts only),
and Questrade's help pages.

## Decision

1. **File.** The `.xlsx` "Export to Excel" file, first worksheet, with exactly these 14
   headers in this order: `Transaction Date`, `Settlement Date`, `Action`, `Symbol`,
   `Description`, `Quantity`, `Price`, `Gross Amount`, `Commission`, `Net Amount`,
   `Currency`, `Account #`, `Activity Type`, `Account Type`.
2. **Cells (Q2).** Amounts, quantities, prices and dates are read as their stored text,
   exactly. `Account #` may be a numeric cell holding an integer. A numeric cell in any
   amount, quantity or price column flags the row: converting a binary double would be a
   guess.
3. **Trade date (Q3).** `Transaction Date` is the trade date (0007). Evidence: in the
   sample every trade settles exactly two business days later, the T+2 rule of the time.
   A row whose settlement date is before its trade date, or more than 5 calendar days
   after it, is flagged.
4. **Amounts.** Cost or proceeds is |`Gross Amount`|, commission is |`Commission`|. The
   row is flagged unless signed `Gross Amount` + `Commission` = `Net Amount` exactly and
   the signs match the side (buy: gross ≤ 0, quantity > 0; sell: gross ≥ 0,
   quantity < 0; commission ≤ 0). Nothing is computed as quantity × price.
5. **Actions** (matched case-insensitively):

   | Action | Result | Verified? |
   |---|---|---|
   | `BUY`, `SELL` | `buy`, `sell` | sample |
   | `DIV`, and blank with `Activity Type` = `Dividends` (Q13) | CAD: skipped; foreign: `foreign_cash_receipt` on the transaction date (the payment date, 0033). A blank action is noted in the report. A negative amount with `TAX WITHHELD` in the description is flagged. | sample (CAD/USD `DIV`, CAD blank) |
   | `FXT` | the two rows of one conversion (same account and date, one per currency, opposite signs) become one `fx_conversion` (0027); an unpaired row is flagged | documented |
   | `REI` (Q6) | `buy`, commission 0 (0020 point 4), cost = \|`Net Amount`\| (the price can be 0), always with a review note: it may instead be a trust's reinvested distribution (`reinvested_distribution`, 0020 point 6). Its internal symbol must be in the map file. | documented |
   | `DIS` with `STK SPLIT` in the description | flagged with the suggestion "split"; other `DIS` flagged | documented |
   | `CIL` | flagged: cash in lieu belongs with its split (0021) | documented |
   | `LIQ`, `RDM`, `RED` | flagged: a redemption may be a sale or a wind-up | documented |
   | `CON`, `DEP`, `EFT`, `WDR`, `INT`, `LFJ`, `FCH`, `HST`, `BRW`, `TFI`, `TF6`, `TFO`, `MGR`, `NAC`, `ADJ`, `GRT`, `EGT` | skipped and counted; `NAC` (name change) and `BRW` (journal between sides) add a report note because 0006 and 0034 may need a hand-written event | documented |
   | blank with any other `Activity Type`, or any other action | flagged | — |

   Tax withheld is flagged here on purpose, unlike Wealthsimple's skip-or-pay split
   (0042 point 6): that split rests on evidence that Wealthsimple's dividend row is the
   gross amount, and no sample or open-source parser shows whether Questrade's matching
   `DIV` row is gross or net, so a payment out of the cash pool could count the tax twice.

   "Flagged" means nothing is proposed for the row; "note" means the event is proposed
   and the report asks the user to check it (0040 point 2). Rows in a registered account
   are skipped before the action is read.

6. **Currency.** The trade currency is the row's `Currency`. A foreign trade with no
   `FXT` row simply uses that currency's cash pool (0034). The export has one `Currency`
   column for the whole row, commission included, so a commission in another currency
   cannot be expressed in it: 0034 point 3's refusal is intentionally unreachable here
   (the generic mapper, which can name a separate commission currency, enforces it).

## Authority

05 rules 2, 3, 6, 7, 8, 11, Part 7 F; decisions 0007, 0020, 0021, 0027, 0033, 0034, 0040.
