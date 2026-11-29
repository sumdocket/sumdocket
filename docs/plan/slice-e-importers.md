# Sumdocket v0.1 slice E — Importers and slip entry: Task Breakdown

Status: **approved** (PR #7, 2026-11-29, "approve all"). Every question in §7 is answered
and recorded as decisions 0040–0045; where this plan and a decision record disagree, the
record wins. Tasks E1–E9 follow.

Scope (decision 0019; 04 §7; v0.1-remainder §2): a Questrade importer, a Wealthsimple
importer, a generic column mapper with schemas the user can save, and T3/T5 slip entry.
T5008 reconciliation is v0.2 (0019 point 2). AI-assisted import is the hosted layer, not
this slice (04 §7).

Binding decisions: 0019 points 3 and 4 (importers propose an events file; formats come
from evidence only), 0007 (trade date drives the calculation), 0020 (ROC per unit; DRIP
is a plain buy; reinvested distributions per account), 0027 (conversions), 0033
(translation dates), 0034 point 3 (mixed-currency commissions refused until an importer
shows the case).

Sources read for this plan: 05 rules 2, 3, 6, 7, 11, 20 and Part 7 C, D and F; 04 §7 and
§12; decisions above; and the format evidence in §1, each item cited where it is used.

Where 05 or the evidence is silent, this plan asks (§7) instead of choosing.

---

## 1. Format evidence

0019 point 4 lists three sources in order: open-source importers (licence checked),
broker help pages, and anonymized user exports. What each gave us:

### 1.1 Questrade

| Fact | Source | Strength |
|---|---|---|
| Export is **Excel (.xlsx)**, from Reports → transaction history → "Export to Excel". No CSV option is documented. | questrade.com "Checking your account activity" and "Tax season FAQ" | broker docs |
| Header row: `Transaction Date`, `Settlement Date`, `Action`, `Symbol`, `Description`, `Quantity`, `Price`, `Gross Amount`, `Commission`, `Net Amount`, `Currency`, `Account #`, `Activity Type`, `Account Type` | tsiemens/acb `src/peripheral/broker/questrade.rs` (test sheet builder) and its `tests/data/questrade_scenarios/*.xlsx` | open source, **MIT** (licence checked) |
| Date cells read like `2026-02-17 12:00:00 AM`; acb takes the leading `YYYY-MM-DD`. | same | open source |
| Action codes acb imports: `BUY`, `SELL`, `DIS`, `LIQ`, `FXT`, `DIV`, `CIL`, `REI`. Codes it ignores: `BRW`, `TFI`, `TF6`, `MGR`, `DEP`, `NAC`, `CON`, `INT`, `EFT`, `RDM`, `LFJ`, `FCH`, blank. Any other code is an error. | same | open source |
| `FXT` rows come **in pairs**, one per currency, giving the two sides of a conversion. | acb `fx_tracker.rs` | open source |
| `REI` (DRIP) rows carry an **internal symbol** (e.g. `Z491275`) and price 0; the real symbol and price are recovered from the description (`REINV@U$42.615`) or from a trade row for the same security. | acb `questrade.rs` tests | open source |
| One `Currency` per row; acb reads `Commission` in that same currency. | acb `questrade.rs` | open source |
| Account type values include `Individual TFSA`, `Individual RRSP`, `Individual margin`. | acb test sheets | open source |

acb's sheets are synthetic. Two doubts they left open, whether numbers arrive as exact
text and whether `Transaction Date` is the trade date (Questrade's API returns
`tradeDate` and `transactionDate` as separate fields), are settled by the export-derived
sample in §1.3.

### 1.2 Wealthsimple

| Fact | Source | Strength |
|---|---|---|
| Activities export is CSV, from Activity → "Download activities"; up to 1,000 rows per download. Covers Trade, managed, chequing and crypto accounts. | help.wealthsimple.com "Statements and documents"; adjustedcostbase.ca Wealthsimple guide | broker docs |
| Original header: `transaction_date,settlement_date,account_id,account_type,activity_type,activity_sub_type,direction,symbol,name,currency,quantity,unit_price,commission,net_cash_amount` | A user's real export quoted on the Portfolio Performance forum (Feb 2026); the same column list on mycostbase.ca | public user post + vendor |
| **Three header variants** exist: the original; `effective_at` replacing `transaction_date`; and the latest with `effective_date` + `effective_time`, adding `account_name`, `description` and an underlying-symbol column (name not published). | mycostbase.ca Wealthsimple page (Nov 2026) | vendor |
| A trailing `As of …` footer line. | mycostbase.ca; tickerscribe.com | vendors |
| Buy/sell side is in `activity_sub_type` (`BUY`, `SELL`), **not** `direction` (which is position direction, e.g. `LONG`). | tickerscribe.com; the forum row (`Trade,BUY,LONG`) | vendor + user post |
| **US-listed securities in CAD accounts are reported entirely in CAD**: `unit_price` is in the cash currency, and the description may carry an "FX Rate" that is informational. | Portfolio Performance forum (poster: US ETFs traded in USD, activity "all reported in CAD"); ombg/portfolio-tracker PR #51 notes checked against a real export | user post + open source (licence not stated, so **facts only**, nothing copied) |
| In-kind transfers have no price; `net_cash_amount` is market value and moves no cash. | ombg/portfolio-tracker PR #51 | open source, facts only |
| `unit_price` can carry 9+ decimals (`139.218036707` in the forum row). | forum row | user post |

**What we do not have:** the full `activity_type` / `activity_sub_type` vocabulary
(dividends, ROC, DRIP, FX conversion, withholding), and the underlying-symbol column name
in the latest variant. Q1 asks for anonymized exports.

### 1.3 Samples checked (Drive: "Q1 Broker Export Samples", 2026-11-29)

The owner's provenance doc lists public sample files. I downloaded each to a scratch
directory **outside the repo** and inspected it. Per that doc's hard rule, no original
file, row or value goes into the repo; only the format facts below do.

**Questrade `Activities.xlsx`** (wukenny/questrade_acb_calculator; export-derived,
account number anonymized, edited in Excel; **no licence**, so a private reference only;
sha256 `a5432de8…3830d`). 49 data rows, all in one RRSP account.

| Finding | Effect on the plan |
|---|---|
| Same 14 columns as §1.1, same order. | Header check confirmed. |
| **Every amount, quantity, price and date is a text cell** (shared string), in shapes like `-1234.56`, `10.00000`, `12.34567890` (illustrative values, not the file's). Only `Account #` is a numeric cell (an integer). No value has more than 8 decimals. | Q2 mostly resolved: the importer reads the stated decimal text exactly. A numeric cell in an amount column is still flagged (Q2 narrowed). |
| On all 30 trades, `Settlement Date` is exactly **2 business days after** `Transaction Date` (all from 2020–2021, the T+2 era). | Q3 resolved by evidence: `Transaction Date` is the trade date. |
| On all 30 trades, signed `Gross Amount` + `Commission` = `Net Amount` exactly. Commission is negative on both buys and sells; quantity is negative on sells; gross is negative on buys. | §2.2 cross-check uses signed values. |
| `Gross Amount` is **rounded to cents**, so it differs from quantity × price where the price has more places (illustration: 3 × 10.005 = 30.015 would be stated as −30.02). | Confirms §2.2: take the stated gross, never the product. |
| Actions seen: `Buy`, `Sell` (title case), `DIV`, `CON`, `BRW`, and **blank**. Blank-action rows have `Activity Type` = `Dividends` and descriptions like "… DIST ON n SHS REC mm/dd/yy PAY mm/dd/yy". | Action match is case-insensitive. Blank action + `Dividends` gets its own row in §2.3. |
| `DIV` rows carry an internal symbol (a letter and six digits), not the ticker; the `Transaction Date` equals the `PAY` date in the description. | USD receipts use that date, which is the payment date 0033 requires. |
| USD buys and sells with **no `FXT` rows** (the USD came from a USD contribution). | FXT pairing is not forced; a USD trade without one just draws on the USD pool (0034). |
| No `REI`, `DIS`, `LIQ`, `CIL` or `FXT` rows. | Those mappings still rest on acb's evidence only (§1.1). |

**Wealthsimple `activities-tfsa.csv`, `activities-chequing.csv`** (davidhayesbc/finance;
explicitly anonymized test fixtures, Apache-2.0; format reference, not broker bytes).

| Finding | Effect on the plan |
|---|---|
| Header is the **original** variant, byte for byte. No BOM, no `As of` footer (may have been stripped). | Variant 1 confirmed from data. |
| `activity_type` / `activity_sub_type` pairs seen: `Trade`/`BUY`, `MoneyMovement`/`EFT`, `MoneyMovement`/`TRANSFER`, `BonusPayment`/`REFER`, `BonusPayment`/`GIVEAWAY`, `AdministrativePayment`/`TRANSFER_FEE_REIMBURSEMENT`, `Interest`/blank, `Dividend`/blank. | §2.4 gains a skip list for the cash-only pairs. |
| Non-trade rows have blank `settlement_date`, `unit_price` and `commission`. | Blank is valid only on rows that are skipped. |
| Fractional quantities (`3.0542`); `net_cash_amount` (−100) is not quantity × `unit_price` (99.99). | Confirms §2.2: cost from `net_cash_amount`. |
| On trades, `settlement_date` = `transaction_date`. Could be anonymization. | Cannot confirm which is the trade date; Q3 stays open **for Wealthsimple only**. |
| The `Dividend` row has no symbol. | A Wealthsimple dividend cannot be tied to a security from this layout; flagged until real data shows otherwise. |

The doc also cites a second header variant, `effective_date,effective_time,settlement_date,
…,activity_sub_type,description,direction,…`, from parser constants in
zimuliu/WealthSimpleCSV2QIF (GPL-3.0; facts only, no code copied). That matches the
"latest" variant in §1.2, minus `account_name`. Both are accepted by exact header match.

### 1.3a Wider search for real exports (2026-11-29)

GitHub code search for both headers and for Questrade description phrases (`WE ACTED AS
AGENT`, `REINV@`, `FXT` with `Individual margin`), plus web search. Result: **no
untouched real export of either broker is public.** About 40 repositories hold
Wealthsimple-layout CSVs; every one inspected is synthetic or anonymized. Two sources add
facts (licences: ombg/portfolio-tracker none stated, steveseguin/finmgr GPL-3.0; facts
only, no code copied):

- **ombg/portfolio-tracker** synthetic Wealthsimple file in the **latest** layout
  (`effective_date,effective_time,settlement_date,account_id,account_name,account_type,…`),
  with pairs and description shapes its PR says were checked against a real export:
  `Trade`/`SELL` (negative quantity), `Dividend`/`-`, `Tax`/`NRT`, `Fee`/`-`,
  `InternalSecurityTransfer`/`-`, `CorporateAction`/`SUBDIVISION`,
  `LegacyCorporateAction`/`NAME_CHANGE`, `MoneyMovement`/`E_TRFIN` and `TRANSFER_TF`,
  `AdministrativePayment`/`MANAGEMENT_FEE_REFUND`, and USD dividend and USD tax rows.
  Descriptions carry `(executed at YYYY-MM-DD)`, `received on …, record date of …` and
  `FX Rate: n`. Its PR states that "executed at" / "received on" equals the
  `effective_date` **or one day later**. So in the latest layout `effective_date` is not
  always the execution date (Q3a).
- **ombg/portfolio-tracker** Questrade parser: `DIS` with `STK SPLIT` in the description is
  a split; blank or `DIV` with `TAX WITHHELD` and a negative amount is withholding tax;
  `DIST` marks a distribution; `LIQ`, `RDM`, `RED` are redemptions; `NAC` is a name
  change; FX rows carry `EXCHANGE RATE n`; account types include `Individual margin`,
  `Individual cash`, `Individual FHSA`, RESP variants.
- **steveseguin/finmgr** reads Questrade dates as **string** cells, consistent with §1.3.

### 1.4 What we take from tsiemens/acb

Column names, action codes and the REI/FXT behaviours above are **facts about Questrade's
format**, which we cite. We copy no code and no test files: our fixtures are written fresh
in the same layout. acb is MIT, so even a structural copy would be allowed with the notice
kept; we credit it in `importer/testdata/README.md` regardless.

---

## 2. How an import works

```
sumdocket import -format questrade|wealthsimple|mapped [-schema FILE]
                 -map MAPFILE -out proposed.jsonl EXPORT...
```

1. **Read** the export(s). Nothing touches the journal (0019 point 3).
2. **Map** each row to zero or one proposed event, or to a *flag*.
3. **Write** `proposed.jsonl` (same JSONL as `load` reads, so the user can edit it) and a
   review report `proposed.review.txt` (Q4 asks whether provenance belongs in the events
   instead).
4. The user reviews and edits, then runs `sumdocket load proposed.jsonl` as today.

The importer refuses the whole file, writing nothing, if the header is not one it knows.
A row is either **mapped**, **skipped** (a known action with no ACB effect, listed by
count and code), or **flagged** (needs a human; listed with row number and reason). Nothing
is silently dropped.

### 2.1 The map file

Exports identify accounts by broker number and securities by ticker. The journal needs
its own IDs, and 05 rule 3 says identity is "not merely ticker". So the importer needs a
user-written map, in the same `key: value` text style as fixture headers:

```
account 11112222: A1
account 11113333: registered      # rows for this account are skipped and counted
security ANIE: S1
security Z491275: S1              # Questrade internal DRIP symbol
```

An unknown account or symbol does not stop the import: every row using it is flagged,
and the report ends with a ready-to-paste block of the missing `account` / `security`
lines. The importer never writes `define_security`: issuer, class and currency are facts
the user must state (05 Part 7 A).

### 2.2 Amounts: no multiplication, no rounding

Engine inputs are limited to 8 decimals (decision 0015). `quantity × price` can exceed
that, and Wealthsimple prices already do. So importers take **totals** the broker states,
never products:

- **Questrade:** cost or proceeds = |`Gross Amount`|; commission = |`Commission`|. The
  row is flagged unless signed `Gross Amount` + `Commission` = `Net Amount` exactly, and
  the signs match the side (buy: gross ≤ 0, quantity > 0; sell: gross ≥ 0,
  quantity < 0; commission ≤ 0). All 30 sample trades pass this check (§1.3).
- **Wealthsimple:** cost = |`net_cash_amount`| − `commission` on a buy; proceeds =
  `net_cash_amount` + `commission` on a sell.
- Any value with more than 8 decimals, or not a plain decimal, flags the row; nothing is
  rounded (Q2).

### 2.3 Questrade action mapping (proposed)

| Action | Proposed event | Notes |
|---|---|---|
| `BUY` | `buy` | trade date = `Transaction Date` (§1.3); action match is case-insensitive |
| `SELL` | `sell` | |
| `REI` | `buy`, commission 0 (0020 point 4) | symbol via map file (internal symbol listed there); flagged if a trust reinvested distribution is possible, see Q6 |
| `FXT` pair | `fx_conversion` (0027) | the two rows must share date and account and have opposite signs; a lone row is flagged |
| `DIV`, `CIL` in USD | `foreign_cash_receipt` (0034) | cash dividends have no ACB effect, but USD received is acquired foreign cash |
| `DIV` in CAD | skipped | no ACB effect |
| blank action, `Activity Type` = `Dividends` | same as `DIV` | trust cash distributions (§1.3). A ROC component is never read from the row; it comes from issuer data as a per-unit `return_of_capital` (05 rule 6, 0020). Q13 |
| `CIL` | flagged | cash in lieu is a disposition of a fraction (05 rule 8); needs the `split` it belongs to |
| `DIS`, `LIQ` | flagged | a "stock distribution" can be a split, a stock dividend (ITA 52(3)) or a spin-off (05 rules 8–10); a liquidation can be a sale or a wind-up. acb guesses buy/sell; we do not. |
| `DEP`, `CON`, `EFT`, `INT`, `FCH`, … (acb's ignore list) | skipped | listed by count |
| anything else | flagged | |

Rows in an account mapped `registered` are skipped and counted (0034 point 1 keeps
registered accounts out; the engine refuses TFSA/RRSP/RRIF).

### 2.4 Wealthsimple mapping (proposed, partial)

| `activity_type` / `activity_sub_type` | Proposed event |
|---|---|
| `Trade` / `BUY` | `buy` |
| `Trade` / `SELL` | `sell` (from the vendor notes; no sample row) |
| `MoneyMovement`/`EFT`, `MoneyMovement`/`TRANSFER`, `BonusPayment`/*, `AdministrativePayment`/*, `Interest`/blank | skipped (CAD cash; no ACB effect), listed by count. Same rows in USD are flagged: foreign cash needs `foreign_cash_receipt` and the vocabulary is unconfirmed. |
| `Dividend` | flagged (no symbol in the sample; §1.3) |
| everything else | flagged until a real export shows the vocabulary (Q1) |

Trade currency is the row's `currency`. For a US-listed security in a CAD account that
means a **CAD** buy of a security whose `define_security` currency is USD. The engine
already accepts that (trade currency is per event). Q5 (§7.0) settles the treatment:
the CAD paid is the ACB (Case A), with `R11.FX.INTEGRATED_CONVERSION` attached.

### 2.5 Generic column mapper

A schema file, saved by the user and reusable, names which column holds each field:

```
schema: my-broker-v1
date-column: Trade Date
date-format: 2006-01-02          # Go reference layout; required, never guessed
action-column: Type
action BUY: buy
action SELL: sell
action DIV: skip
account-column: Account
symbol-column: Ticker
quantity-column: Shares
amount-column: Gross             # total, never price × quantity (§2.2)
commission-column: Fees
currency-column: Currency
settlement-column: Settle Date   # optional; defaults to the date column
```

Only `buy`, `sell` and `skip` are mappable in v0.1. Anything richer (conversions,
distributions) needs a dedicated importer built from evidence. Unmapped action values flag
the row. The Questrade and Wealthsimple importers are **not** schemas: they need pairing
(FXT), symbol recovery (REI) and header-variant detection that a column map cannot say.

### 2.6 CAD commission on a USD trade

0034 point 3 refuses a commission in a currency other than the trade's "until an importer
shows the case". Findings:

- **Questrade:** one `Currency` per row, and acb reads the commission in it. No evidence of
  a CAD commission on a USD row.
- **Wealthsimple:** stock trades are commission-free; US-listed trades in CAD accounts are
  wholly CAD (§1.2). The FX fee is inside the CAD price, not a separate commission.
- **Generic mapper:** a broker could put commission in another currency (no evidence for
  any named broker yet).

So the case has **not** surfaced. Proposal: keep the refusal. The generic mapper gets an
optional `commission-currency-column`; a row where it differs from the trade currency is
flagged with a message pointing to 0034. Q7 confirms.

---

## 3. Slip entry (T3/T5)

What 05 says:

- **T3 box 42** is ROC: a positive amount reduces ACB, a negative one increases it (rule 6).
- "A consolidated broker T3 total cannot establish allocation among securities", and
  "annual total-only allocation is unsafe where intervening trades occurred" (rule 6).
- "Adding every T3 capital-gain amount to ACB is wrong"; phantom adjustments need
  reinvestment evidence; "flag unallocatable amounts for human confirmation rather than
  guessing" (Part 7 C).
- 0020 point 2 already refuses total-only ROC entry.

So a box 42 total **cannot become an ACB event** on its own. Proposal for slip entry:

1. A new `slip` event records what a slip says: taxpayer, slip type (`T3` or `T5`), tax
   year, issuer, security (if the slip is per security), and box amounts. It has **no ACB
   effect**.
2. At year end, for each T3 with box 42 for one security, the engine compares box 42 with
   the total of that year's `return_of_capital` events for that security × units held on
   each record date. A difference is a **flag** in the year summary
   (`R06.SLIP.BOX42_MISMATCH`, wording per Q8), never an adjustment.
3. A T3 with no security, or covering several, is flagged as unallocatable.
4. **T5:** nothing on a T5 changes ACB. Q9 asks whether T5 entry belongs in v0.1 at all.
5. T3 box 21 (capital gains) is reported separately from dispositions (05 rule 20: "a T3
   allocation is separate from gain on selling units"). Whether the year summary should
   show it, and on which Schedule 3 line, is Q10; the line number must come from the CRA
   guide for the year's rule pack, not from this plan.

---

## 4. Packages

- `importer`: `Proposal` (events, flags, skips, provenance), the map-file reader, the
  JSONL and review writers. Stdlib only.
- `importer/xlsx`: a minimal reader for the first worksheet of an `.xlsx`, using
  `archive/zip` and `encoding/xml`: shared strings, inline strings, and numeric cells as
  their **exact stored text**. No formulas, no styles. Zero dependencies, consistent with
  the engine.
- `importer/questrade`, `importer/wealthsimple`, `importer/mapped`.
- `cmd/sumdocket`: `import` command.
- `event`, `engine`, `ledger`: the `slip` event and the box 42 check (§3).

---

## 5. Tasks (after §7 is answered)

Each task: tests first, gofmt, lint, CI green on all three OSes, self-review, one commit.

- **E1. Decisions.** Record the answers as 0040 onward.
- **E2. Proposal, map file, writers.** `importer` package; golden tests for the JSONL and
  review output; provenance per Q4.
- **E3. xlsx reader.** Tests with hand-built `.xlsx` files (zipped XML written by the
  test), covering shared strings, inline strings, numeric text, empty cells, a missing
  sheet, and a zip bomb size limit.
- **E4. Questrade.** Header check, the §2.3 table, FXT pairing, REI symbol via map,
  registered skip, amount cross-check. Fuzz the parser.
- **E5. Wealthsimple.** Three header variants, BOM, `As of` footer, §2.4 table. Fuzz.
- **E6. Generic mapper.** Schema reader with line-numbered errors; buy/sell/skip only.
- **E1a. Integrated-conversion citation.** `R11.FX.INTEGRATED_CONVERSION` in the
  registry and golden, emitted by the engine per Q5 / Q5a; fixture R11-21. Lands before
  E5 so the Wealthsimple importer's output is cited from the start.
- **E7. Slip event and box 42 check.** Event, validation, year-summary flag, citation.
- **E8. CLI and docs.** `import` command; README section; `importer/testdata/README.md`
  with every source in §1.
- **E9. End-to-end.** Each importer's fixture runs import → load → year, and the result is
  compared to a hand-written events file for the same activity.

**As built** (all on PR #7):

- **E1a** before the importers: `R11.FX.INTEGRATED_CONVERSION`, fixture R11-21, and a new
  citation kind `secondary` for non-government commentary.
- **E2** provenance is an embedded `event.Sourced` in every kind; `Origin()` is part of
  the `Event` interface, so the compiler guarantees every kind carries it. The source is
  written last in the canonical form and enters the hash chain.
- **E3** reader in `importer/xlsx`; test workbooks are built from plain-text tables by
  `importer/internal/xlsxtest`.
- **E4/E5/E6** share `importer.RowError`, `Flagf`, `Settle`, `Propose`,
  `CheckSettlement` and the fixture runner in `importer/internal/golden`. REI is proposed
  as a buy with a review note (0041 updated to say so). A zero commission is never flagged
  for its currency. Wealthsimple `Tax/NRT` in CAD is flagged, as 0042's "anything else"
  row says; a follow-up could skip it, since it has no ACB or cash-pool effect.
- **Robustness:** each importer has a deterministic mutation test (1,000–2,000 corrupted
  exports per fixture) that runs in CI; it found a `csv.FieldPos` call before an error
  check. Go's fuzz engine stalls on this target in our environment (every input returns
  in about a millisecond; the stall is inside the engine), so the fuzz functions stay as
  seed tests and the mutation tests do the exploring.
- **E7** summary section `t3` with `box_42_checks`; codes `R06.SLIP.BOX42_MATCHES`,
  `R06.SLIP.BOX42_MISMATCH`, `R06.SLIP.UNALLOCATABLE`, `R20.REPORT.T3_CAPITAL_GAINS`;
  fixtures R6-07..09 (named in the R6 series rather than SL-01..03).
- **Review fixes (PR #7 review of bbac016):** the latest Wealthsimple layout notes every
  row whose date falls back to `effective_date`; Questrade checks every date and amount
  column for number cells on every row, read or not; Wealthsimple foreign-currency
  trades carry the unverified note; the xlsx reader stores cells sparsely, so a far
  column cannot inflate memory; `import` reserves both output names before writing and
  removes only what it created on failure; registered-account skips keep the broker
  code; every importer panics if a data row ends without an outcome; fixture R6-10
  covers a negative box 42; import → load → ledger/year equivalence tests now cover all
  three formats. `xlsxtest` moved to `internal/xlsxtest` so the CLI tests can use it.
- **E8/E9** `sumdocket import` writes `<out>` and `<out without extension>.review.txt`,
  never replacing a file; the end-to-end test runs import → load → ledger. The format
  sources are in `importer/testdata/README.md`.

---

## 6. Fixtures

All synthetic, in-repo, plain text (the `.xlsx` is generated by a test helper from a
plain-text table, so the reviewed source is text). Provenance labels as before.

| ID | Input | Expect |
|---|---|---|
| IQ-01 | Questrade: CAD buy and sell, commission | `buy`/`sell` with gross amounts; R2 numbers match hand calc |
| IQ-02 | Questrade: USD buy + FXT pair | `fx_conversion` then USD `buy` |
| IQ-03 | Questrade: REI with internal symbol mapped | `buy`, commission 0 |
| IQ-04 | Questrade: REI symbol not in map | flagged; missing-line block in report |
| IQ-05 | Questrade: DIS, LIQ, CIL, unknown code | four flags, no events |
| IQ-06 | Questrade: TFSA account mapped registered | skipped, counted |
| IQ-07 | Questrade: Net ≠ Gross ± Commission | flagged |
| IQ-08 | Questrade: 9-decimal value | flagged, not rounded |
| IQ-09 | Questrade: USD DIV | `foreign_cash_receipt` on the payment date |
| IQ-10 | Questrade: blank action with `Dividends`, CAD and USD | CAD skipped; USD `foreign_cash_receipt` |
| IQ-11 | Questrade: amount stored as a numeric cell | flagged |
| IQ-12 | Questrade: title-case `Buy`/`Sell` and USD trade with no FXT | mapped; USD drawn from pool |
| IW-01..03 | Wealthsimple: each header variant, one buy and one sell | same events from all three |
| IW-04 | Wealthsimple: `As of` footer and BOM | ignored cleanly |
| IW-06 | Wealthsimple: the cash-only pairs of §1.3, CAD and one USD | CAD skipped and counted; USD flagged |
| IW-07 | Wealthsimple: `Dividend` with no symbol | flagged |
| IW-05 | Wealthsimple: US-listed buy in CAD | CAD `buy`; ACB = CAD paid; `R11.FX.INTEGRATED_CONVERSION` |
| R11-21 | Engine: CAD buy and CAD sell of a USD security, no rates file needed | ACB and proceeds as stated in CAD; the reason code on both rows; no USD pool activity |
| IM-01 | Mapper: valid schema | events |
| IM-02 | Mapper: unknown action value, bad date | flags with row numbers |
| IM-03 | Mapper: commission currency differs | flagged citing 0034 |
| SL-01 | T3 box 42 equals the ROC events' total | no flag |
| SL-02 | T3 box 42 differs | `BOX42_MISMATCH` flag; ACB unchanged |
| SL-03 | T3 with no security | unallocatable flag |

---

## 7. Questions

### 7.0 Answers so far (owner, 2026-11-29)

- **Q1: build them, label and flag.** REI, DIS, CIL, FXT, Wealthsimple sells and USD
  handling are built from acb's semantics and the vendor notes. Each such mapping is marked
  in code as "documented, not verified against a real export". A row that hits one gets a
  note in the review report, not a refusal. Real exports from early users verify them later.
- **Q3: yes.** Wealthsimple `transaction_date` is the trade date, as Questrade's
  `Transaction Date` is. Both importers flag a row whose settlement date is before the
  trade date, or more than about 5 days after it. See Q3a for the latest layout.
- **Q5: resolved (citations verified by the owner), with a recorded caveat.**
  - **Case A, integrated conversion** (the broker converts CAD to USD as part of the
    trade, or the account is CAD): ACB = the actual CAD paid, including the FX spread and
    fees, counted once. No BoC translation; nothing goes through a USD cash pool.
  - **Case B, USD already in the account:** two legs, as already built (0024, 0033,
    0034). The security's ACB is the USD cost at the trade-date rate; spending the USD is
    a disposal of USD cash against its own CAD ACB, so earlier conversion costs land in the
    currency gain or loss (subject to the $200 net exclusion, 0029), not in the shares.
    Authority for the disposal timing: archived IT-95R para 13.
  - **Authority and its limits, to be written into the decision verbatim:**
    - Direct support for Case A is **author guidance, not CRA**: adjustedcostbase.ca
      replies of 2 Apr 2024 ("you can simply use the CAD$ amount as the purchase price")
      and 22 Jan 2018 ("Your ACB of the USD$ would reflect the 1.5% conversion fee").
    - Official sources are consistent but **silent on an embedded retail spread**: ITA
      261(1) ("another rate of exchange that is acceptable to the Minister"); Folio
      S5-F4-C1 paras 1.4–1.6 (conditions for alternative rates); T4037 (commissions and
      legal fees are part of ACB; FX spread never classified). No on-point CRA technical
      interpretation was found.
    - adjustedcostbase.ca's older annual-average-rate allowance is **outdated** (CRA
      removed that wording) and is **not** implemented.
    - The spread-allocation policy is recorded as **pending confirmation by a Canadian tax
      specialist**. It is not silently assumed: every row that relies on it carries a
      reason code saying so (below).
  - **Engine effect.** Case A is already expressible: a `buy` in CAD of a security whose
    `define_security` currency is USD. What is missing is the citation. A new reason code,
    proposed `R11.FX.INTEGRATED_CONVERSION`, goes on any buy or sell whose trade currency
    is CAD for a non-CAD security. Its golden text cites the sources above and states the
    pending-confirmation caveat. This fills the purchase side; the proceeds side is Q5a.
  - **Doc 05:** the owner adds the rule there; this repo cites the decision record until
    05 carries it.
- **Q13: by `Activity Type`, never by the blank action alone.** Blank action +
  `Dividends` is treated as a dividend, and the report notes the blank action. Blank
  action + anything else is flagged. (The sample's rows are RRSP, so the registered rule
  skips them anyway. ROC and reinvested distributions are the ACB-critical cases, which is
  why flagging beats guessing.)
- **Leans stated, to confirm when the decisions are written:** Q4 (b), a `source` field on
  events; Q6, REI → `buy` + flag; Q9, drop T5 to v0.2; Q11, skip and count registered rows.
- **Researched recommendations, awaiting one approval (2026-11-29):**
  - **Q2: approve as proposed.** Evidence: the export-derived Questrade sample stores
    every amount as text and only `Account #` as an integer (§1.3); finmgr reads dates as
    strings (§1.3a). Converting a binary double would be a guess, so a numeric amount cell
    flags the row.
  - **Q3a: trade date = "executed at" in the latest Wealthsimple layout,** else
    `effective_date`; the report notes rows where they differ. Evidence: ombg PR #51,
    checked against a real export, says "executed at" is the effective date or one day
    later (§1.3a). The ~5-day settlement-gap flag from Q3 applies on top.
  - **Q5a: yes, the same rule on the sell side, same code and caveat.** Proceeds = actual
    CAD received when the broker converts as part of the sale. Support is the same class
    as Q5 (author guidance, not CRA): adjustedcostbase.ca replies of 5 Oct 2015 (a sale's
    conversion fee can be included "as a reduction in the proceeds") and 21 Mar 2016 ("use
    the actual exchange rate used for the conversion when an actual conversion occurs").
    T4037 (2025) translates proceeds at the rate "in effect at the time of the sale" and
    says CRA generally accepts other rates meeting the Folio's criteria. The same author's
    12 Mar 2017 reply advises against spread rates **when no conversion occurs**, which
    matches Case B. Pending tax-specialist confirmation, like Q5.
  - **Q7: keep 0034's refusal; the mapper flags.** No evidence of the case in either
    broker (§2.6), so nothing to build from.
  - **Q8: approve §3.** It is a direct reading of 05 rule 6 ("a consolidated broker T3
    total cannot establish allocation") and Part 7 C ("flag unallocatable amounts").
  - **Q10: yes, show T3 box 21 apart from dispositions, as line 17600 in the 2025 rule
    pack** (2026 nil and refused, as with 13199/13200). Evidence: T4037 (2025) says slip
    amounts are reported "on lines 17400 and 17600"; Schedule 3 assigns 17400 to T5,
    T5013 and T4PS slips and 17600 to T3 slips (5000-S3, line text). Never added to ACB
    (05 Part 7 C). With T5 dropped (Q9), only 17600 is needed.
  - **Q12: approve buy/sell/skip only.** Richer kinds need pairing and description
    parsing that a column map cannot express (§2.5).

**Q5a (new). The sell side of Case A.** A US-listed security sold in a CAD account
reports CAD proceeds net of the broker's spread. The research covered purchases. Apply
the same rule to proceeds (proceeds = actual CAD received, spread reducing them once, same
reason code and caveat)? Wealthsimple applies its conversion fee to both buys and sells
(sparxtrading.com review), so the case will occur. I will not assume it.

**Q3a (new). Latest Wealthsimple layout.** §1.3a: in that layout the description's
"executed at" date can be one day **after** `effective_date`. If `effective_date` is used
as the trade date, a US trade can land a day early and get the wrong day's BoC rate (and,
near December 31, the wrong year). Proposal: in the latest layout, the trade date is the
"executed at" date when the description has one, and `effective_date` otherwise; a row
where they differ gets a note. The original layout keeps `transaction_date` as you said.

1. **Remaining gaps after the Drive samples (§1.3).** Still unseen in any sample:
   Questrade `REI`, `DIS`, `LIQ`, `CIL`, `FXT`, and any non-registered account; a
   Wealthsimple `SELL`, a USD row, a DRIP, a ROC distribution and an FX conversion. Is
   building those mappings from acb's evidence and vendor notes acceptable (each flagged
   as such in the code comments and fixtures), or should E4/E5 stop at what the samples
   show until an export with those rows is available?
2. **Numeric cells (narrowed).** The Questrade sample stores every amount as exact text;
   only `Account #` is numeric. I propose: integers in `Account #` are accepted; a numeric
   cell in any amount, quantity or price column flags the row rather than being converted
   from a binary double. Approve?
3. **Trade date.** Questrade: resolved, `Transaction Date` is the trade date (all 30
   sample trades settle T+2 after it). Wealthsimple: the sample has equal dates on
   trades, so it cannot tell. Use `transaction_date` (or `effective_date` / `effective_at`)
   as the trade date, which is what every vendor note in §1.2 implies?
4. **Provenance.** Where should "row 17 of Activities_2025.xlsx (sha256 …)" live:
   (a) only in the review report, or (b) in an optional `source` field on each event,
   which then enters the hash chain and the journal? (b) makes every number traceable to
   its broker row forever; it adds a field to every event kind.
5. **US-listed security bought in CAD (Wealthsimple).** The broker reports a CAD amount
   that already includes its FX conversion and fee. Is the ACB the CAD actually paid,
   with no Bank of Canada translation (the consideration was CAD)? 05 rule 11 says to
   compute in CAD with BoC rates for foreign amounts, but it does not address a purchase
   paid in CAD. I will not choose this.
6. **REI rows.** A Questrade `REI` is usually a DRIP (cash dividend → `buy`). It can also
   be a trust's reinvested capital-gains distribution, which is a `reinvested_distribution`
   (0020 point 6) and may be followed by a consolidation. The row alone cannot tell them
   apart. Map to `buy` and flag for review, or flag only?
7. **CAD commission on USD trades.** Confirm: keep 0034's refusal, since neither broker
   shows the case, and flag such rows in the generic mapper (§2.6)?
8. **Slip entry model.** Approve §3: a `slip` event with no ACB effect, plus a year-end
   comparison of T3 box 42 with the ROC events, flagged on mismatch? The alternative,
   converting box 42 to per-unit ROC when units did not change all year, is not in this
   plan because 05 rule 6 says a total cannot establish allocation; tell me if you want it
   considered.
9. **T5.** Nothing on a T5 changes ACB. Keep T5 entry in v0.1 (recorded, displayed, no
   engine effect), or drop it to v0.2 with T5008?
10. **T3 box 21.** Should the year summary show slip capital gains separately from
    dispositions? If yes, I need the Schedule 3 line for each rule-pack year from the CRA
    guide, added to the rule pack the same way 13199/13200 were.
11. **Registered rows.** Skip and count rows in accounts mapped `registered` (my
    proposal), or refuse the whole import so the user splits the export first?
12. **Generic mapper scope.** Only `buy`, `sell`, `skip` in v0.1 (§2.5)?
13. **Questrade distribution rows.** Blank-action rows with `Activity Type` = `Dividends`
    are trust cash distributions. Treat them like `DIV` (CAD skipped and counted, USD
    becomes a `foreign_cash_receipt`), with any ROC entered separately from issuer data?
