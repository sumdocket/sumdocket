# Sumdocket v0.1 slice E — Importers and slip entry: Task Breakdown

Status: **draft for review.** Nothing in §5 is built until the questions in §7 are
answered and recorded as decisions (0040 onward).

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

**What we do not have:** a real Questrade file. acb's sheets are synthetic and store every
cell as text. A real export may store numbers as numeric cells, and an `.xlsx` numeric cell
holds a binary double written out as text (e.g. `596.61000000000001`). That matters for
exact arithmetic (Q2). We also cannot tell from the evidence whether `Transaction Date` is
the trade date: Questrade's API returns `tradeDate` and `transactionDate` as **separate**
fields (Questrade API docs, `accounts/:id/activities`), and acb simply treats the export's
`Transaction Date` as the trade date (Q3).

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

### 1.3 What we take from tsiemens/acb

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
  row is flagged unless |`Net Amount`| = |`Gross Amount`| ± |`Commission`| exactly (sign
  by side).
- **Wealthsimple:** cost = |`net_cash_amount`| − `commission` on a buy; proceeds =
  `net_cash_amount` + `commission` on a sell.
- Any value with more than 8 decimals, or not a plain decimal, flags the row; nothing is
  rounded (Q2).

### 2.3 Questrade action mapping (proposed)

| Action | Proposed event | Notes |
|---|---|---|
| `BUY` | `buy` | trade date per Q3 |
| `SELL` | `sell` | |
| `REI` | `buy`, commission 0 (0020 point 4) | symbol via map file (internal symbol listed there); flagged if a trust reinvested distribution is possible, see Q6 |
| `FXT` pair | `fx_conversion` (0027) | the two rows must share date and account and have opposite signs; a lone row is flagged |
| `DIV`, `CIL` in USD | `foreign_cash_receipt` (0034) | cash dividends have no ACB effect, but USD received is acquired foreign cash |
| `DIV` in CAD | skipped | no ACB effect |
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
| `Trade` / `SELL` | `sell` |
| everything else | flagged until a real export shows the vocabulary (Q1) |

Trade currency is the row's `currency`. For a US-listed security in a CAD account that
means a **CAD** buy of a security whose `define_security` currency is USD. The engine
already accepts that (trade currency is per event), but whether it is correct tax
treatment is Q5.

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
- **E7. Slip event and box 42 check.** Event, validation, year-summary flag, citation.
- **E8. CLI and docs.** `import` command; README section; `importer/testdata/README.md`
  with every source in §1.
- **E9. End-to-end.** Each importer's fixture runs import → load → year, and the result is
  compared to a hand-written events file for the same activity.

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
| IQ-09 | Questrade: USD DIV | `foreign_cash_receipt` |
| IW-01..03 | Wealthsimple: each header variant, one buy and one sell | same events from all three |
| IW-04 | Wealthsimple: `As of` footer and BOM | ignored cleanly |
| IW-05 | Wealthsimple: US-listed buy in CAD | CAD `buy` (only if Q5 approves) |
| IM-01 | Mapper: valid schema | events |
| IM-02 | Mapper: unknown action value, bad date | flags with row numbers |
| IM-03 | Mapper: commission currency differs | flagged citing 0034 |
| SL-01 | T3 box 42 equals the ROC events' total | no flag |
| SL-02 | T3 box 42 differs | `BOX42_MISMATCH` flag; ACB unchanged |
| SL-03 | T3 with no security | unallocatable flag |

---

## 7. Questions

1. **Real exports.** The plan cannot finish the Wealthsimple vocabulary, or check
   Questrade numeric cells, without real files. Can you provide anonymized exports
   (numbers and names changed, layout untouched): one Questrade `.xlsx` and one
   Wealthsimple CSV covering buys, sells, a DRIP, a cash dividend in USD, a ROC
   distribution and an FX conversion? Until then E5 builds only the trade rows, and E4
   assumes cells may be numeric (Q2).
2. **Numeric cells.** If a Questrade cell stores `596.61000000000001`, should the importer
   (a) flag the row (strict; the user fixes the value), or (b) take the shortest decimal
   that round-trips to the same double (`596.61`), recording in the review report that
   it did? (b) is what Excel shows the user; it is a parsing rule, not tax behaviour, but
   it does change a stated number, so I am asking.
3. **Questrade `Transaction Date`.** Treat it as the trade date (what acb does), or flag
   every trade until a real export shows a row whose settlement date proves the
   relationship (e.g. T+1 for equities after May 2024)? I propose: treat it as the trade
   date, and the review report states that assumption once.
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
