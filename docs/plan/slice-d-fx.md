# Sumdocket v0.1 slice D — Foreign currency and T1135: Task Breakdown

Status: **draft for review.** No code has been written for this slice.

Scope (decision 0019; v0.1-remainder §2): 05 rule 11 (foreign-currency securities and
cash, Bank of Canada rates, the ITA 39(1.1) $200 exclusion) and 05 rule 13 (the T1135
flag). Decisions 0022 (opening foreign cash) and 0024 (offline rates file) are binding.
Sources read again for this plan: 05 rules 3, 4, 6, 11, 13 and Part 7 D; decisions 0007,
0010, 0012, 0015, 0022, 0024; the Bank of Canada exchange-rate and Valet pages cited in §1.

Where 05 is silent, this plan asks (§6) instead of choosing. Each question names the
behaviour the plan uses **only if you approve it**.

---

## 1. Bank of Canada rates file

### 1.1 Where the rates come from

- **Publisher.** The Bank of Canada daily exchange rates. Each is an indicative average,
  published once per business day by 16:30 ET, and expressed as **1 unit of foreign
  currency in Canadian dollars**. 05 rule 11 names this rate; 05 Part 7 D notes it is
  indicative.
- **Channel.** The Bank's Valet API: free, keyless, and the Bank asks callers to cache
  daily data rather than re-request it. That matches a file the user downloads once and
  keeps.
- **What the user downloads.** A Valet *observations* response in **JSON**, either:
  - one series: `https://www.bankofcanada.ca/valet/observations/FXUSDCAD/json`, or
  - the daily group: `https://www.bankofcanada.ca/valet/observations/group/FX_RATES_DAILY/json`.

  Date-range query parameters (`start_date`, `end_date`) narrow the file. I could not
  fetch the Valet endpoint reference to confirm their exact names, so the README
  instructions will be checked against a real download before D7 ships.
- **The engine never fetches.** It reads files named on the command line (decision 0024
  point 1). No network code goes into any package.

### 1.2 Accepted format (exactly)

The parser accepts the Valet observations JSON and nothing else (Q1):

```json
{
  "terms": {"url": "https://www.bankofcanada.ca/terms/"},
  "seriesDetail": {
    "FXUSDCAD": {"label": "USD/CAD", "description": "...", "dimension": {"key": "d", "name": "Date"}}
  },
  "observations": [
    {"d": "2025-01-02", "FXUSDCAD": {"v": "1.4389"}},
    {"d": "2025-01-03", "FXUSDCAD": {"v": "1.4410"}}
  ]
}
```

Rules:

1. **Series.** Only keys of `seriesDetail` matching `FX<CCC>CAD`, with CCC three
   uppercase letters, are rates. The currency is CCC. Other series in a group file are
   ignored. The direction is fixed by the name: 1 CCC = v CAD. No inverse series are
   accepted, so the engine never divides by a rate.
2. **Observation date.** `d` is `YYYY-MM-DD`. Dates must be strictly increasing; a
   duplicate or out-of-order date refuses the file.
3. **Value.** `v` is a decimal string, parsed exactly into `big.Rat` (decision 0015). It
   must be positive. A non-numeric, empty, zero or negative value refuses the file. The
   decimal places allowed are Q2.
4. **Absent series in a row.** In a group file, a row without a key for a series means
   no rate for that series that day. This is how the group shows currencies the Bank
   started or stopped publishing (for example, the ringgit, zloty and baht were added and
   the ruble and riyal dropped in May 2026).
5. **Unknown top-level keys** are ignored, so a Bank-side addition does not break old
   installs. Missing `seriesDetail` or `observations` refuses the file.

Refusals while reading the file raise **E.R11.RATES_FILE_INVALID** and name the file,
the observation and the rule broken.

### 1.3 How the file is versioned

Sumdocket does not invent a version number. A rates file is identified by **what it
is**:

- **Identity:** the SHA-256 of the file's exact bytes.
- **Coverage, per series:** the first and last observation dates carrying a value.

The ledger header lists every rates file used: path as given, SHA-256, and for each
series used, its coverage. Every translated amount (§2) records the series, the leg's
date, the observation date used, the rate as published, and the SHA-256 of the file it
came from. That is decision 0024 point 3 (source, date, direction) with a content
address in place of "source".

**Reproducibility:** state is a pure function of (events, rule pack, as-of date, rates
files). The same inputs give byte-identical output on every OS. A newer download with
more days changes nothing already translated, because published days do not move; if
one ever did, the conflict rule below catches it.

**Several files.** `-rates` may be repeated (one file per series, or overlapping years).
The files are merged per series. If two files give **different** values for the same
series and date, the run is refused with **E.R11.RATE_CONFLICT**, naming both files and
both values. Identical overlaps are fine.

The files are not copied into the SQLite store in this slice. Decision 0024 says the
rates are passed alongside the events, and a store table would add a second source of
truth (Q3).

### 1.4 What happens when a needed date has no rate

05 rule 11: "where a rate is ordinarily quoted but absent that day, use the closest
preceding quoted day." The engine reads "absent that day" as a gap the file **proves**
is closed: a later observation for the same series exists. That gives a sharp boundary,
per series:

| The leg's date D… | Engine does | Code |
|---|---|---|
| has an observation | uses it | R11.FX.TRANSLATED |
| has none, but an observation exists both before and after D | uses the closest preceding one (weekends, Bank holidays) | R11.FX.PRECEDING_DAY |
| falls after the series' last observation | **refuses**; today's rate may not be published yet, or the file is stale. Fix: download a newer file. | E.R11.RATE_NOT_COVERED |
| falls before the series' first observation | **refuses**; the closest preceding day is not in the file, or the currency was not yet quoted | E.R11.RATE_NOT_COVERED |
| uses a currency with no `FX<CCC>CAD` series in any file | **refuses** | E.R11.SERIES_MISSING |
| falls in a gap longer than the limit (Q4) | **refuses**, the file looks truncated or hand-edited | E.R11.RATE_GAP |

Consequences, stated plainly:

- **A trade on the last day of the file's data, or a weekend after it, is refused** until
  the user downloads a file that runs past it. Using Friday's rate for a Saturday leg is
  only correct if no rate was published on Saturday. The engine requires a later
  observation to prove it, rather than assume.
- **A discontinued currency** (the ruble after May 2026) is refused after its last
  observation. It is no longer "ordinarily quoted", so the preceding-day rule does not
  reach it.
- **The as-of date needs no rate.** Only dated legs do. A refusal is never downgraded to
  a provisional result: provisional (decision 0004) means a window may still close, not
  that an input is missing.
- **No alternative rates.** 05 Part 7 D allows other independently published rates under
  CRA's consistency conditions. This slice accepts Bank of Canada files only (Q5).

---

## 2. Rule 11 model

### 2.1 Which date's rate

Each leg is translated at its own date (05 rule 11; decision 0024 point 2):

- trades, with commissions: the trade date (decision 0007);
- returns of capital and reinvested distributions: the record date that already drives
  them (decision 0020). 05 rule 6 says "distribution-date rate", so Q7 confirms that
  record date is that date;
- foreign cash receipts and payments: their own date.

The translated CAD amount is exact (rate × amount, no rounding). Rounding happens only
for display (decision 0015). The 05 example then gives exactly: 1,010 × 1.30 = 1,313;
1,200 × 1.40 = 1,680; 10 × 1.40 = 14; gain 353.

### 2.2 Foreign cash is property

05 rule 11 design fact 2: paying USD for shares disposes of USD. So there is **one cash
pool per taxpayer per currency**, across all taxable accounts. This is identical-property
averaging (05 rule 3), on the same terms as securities. Registered accounts stay out.

| Event | Effect on the security pool | Effect on the cash pool |
|---|---|---|
| `buy` in CCC | cost = translated (price × qty + commission) | **disposes** the same CCC amount; proceeds = that same CAD figure |
| `sell` in CCC | proceeds = translated gross; expense = translated commission | **acquires** the net CCC received, cost = translated net |
| `return_of_capital` in CCC (cash) | ACB reduced by the translated amount | acquires the CCC received, cost = translated amount |
| `reinvested_distribution` in CCC | cost = translated amount | none: the cash never reached the account (decision 0020) |
| `fx_conversion` (new) | — | one currency disposed, the other acquired (Q8) |
| `foreign_cash_receipt` (new): dividend, interest, deposit | — | acquires, cost = translated amount |
| `foreign_cash_payment` (new): fee, withdrawal, spending | — | disposes, proceeds = translated amount |
| `opening_foreign_cash` (new, decision 0022 point 4) | — | opening pool: amount + attested CAD cost, first event for that currency |

A disposal that exceeds the pool is refused with **E.R11.INSUFFICIENT_CASH**, in the same
way as an oversell (decision 0010). The message tells the user which conversion,
receipt or opening balance is missing. The engine never invents the cash.

A currency gain or loss is: proceeds − (pool ACB × amount ÷ pool amount). Each one is a
row with reason R11.CASH.GAIN or R11.CASH.LOSS. Whether rule 4 can deny a currency loss
is Q9.

**Mixed-currency trades.** A commission in a currency other than the trade's is refused
(E.EVENT.INVALID) until an importer shows the case (Q10).

### 2.3 The $200 exclusion (ITA 39(1.1))

Per taxpayer and year, for individuals (trusts are not modelled):

- net = Σ currency gains − Σ currency losses, across all currencies;
- if |net| ≤ 200, reportable = 0;
- otherwise reportable = net − 200 for a gain, or net + 200 for a loss.

05 gives the gain-side example (350 − 50 = 300 → 100). The loss side follows the same
05 sentence ("net foreign-currency capital gain/loss exclusion"); its fixture is marked
as derived from that sentence. Securities gains are never part of this netting.

`YearSummary` gains a `currency` block: gains, losses, net, excluded and reportable, each
cited. Reportable currency gain or loss flows into net capital gain and the inclusion
rate (rule 12). Which Schedule 3 line it belongs on is Q11. Until that is verified, the
`year -schedule3` output for a year with currency gains or losses is refused with
E.R20.SCHEDULE3_UNVERIFIED, like decision 0023's handling of 2026.

---

## 3. Rule 13 model (T1135 flag)

Per taxpayer and year:

- **Specified foreign property cost amount at any time.** Recompute the aggregate after
  every event in the year, then take the maximum and the date it was first reached.
  Cost amount = the CAD ACB of each specified-foreign-property security pool, plus the
  CAD ACB of foreign cash held in accounts located outside Canada.
- **Trigger:** max **> 100,000.00** (exactly 100,000 does not trigger).
- **Form part:** Part B if max **≥ 250,000.00**, otherwise Part A.
- Market value plays no part (05 rule 13).

Which property is specified foreign property needs facts the engine cannot infer: a
foreign-listed Canadian company is not foreign property, and a Canadian fund is not
looked through (05 rule 13). So:

- `define_security` gains `specified_foreign_property: true|false`, user-attested.
- `define_account` gains `location: canada|foreign`, user-attested (Q14). USD cash at a
  Canadian broker counts only if Q14 says so.
- If any security held during the year lacks the attribute, the T1135 block is refused
  with **E.R13.SFP_UNDECLARED**, naming the securities. The rest of the summary still
  computes.

Output: `YearSummary.t1135` = {max_cost_amount, first_reached, required, part}, with
reasons R13.T1135.REQUIRED or R13.T1135.NOT_REQUIRED, plus R13.T1135.PART_B where it
applies. It is a flag and a figure, not the form. Per decision 0019, the T1135 report
itself is v0.2.

---

## 4. Tasks

Same conventions as before: tests first, one commit per task, CI green on all three OSes,
self-review at the end of each.

**D1 — `fx` package: rates file reader and table.**
Files: `fx/fx.go`, `fx/fx_test.go`, `fx/testdata/*.json`.
`Read(name string, r io.Reader) (*File, error)`; `Merge(files ...*File) (*Table, error)`;
`(*Table).Rate(currency string, d date.Date) (Translation, error)`.
`Translation` = {Series, LegDate, ObservedDate, Rate, Preceding, FileSHA256}.
Tests cover every §1.2 rule and every row of the §1.4 table, the conflict rule,
group versus single-series files, and the hash. Error codes are added to the registry and
the hand-reviewed golden.

**D2 — events.**
Lift E.SCOPE.NON_CAD for any currency other than CAD. New kinds: `fx_conversion`,
`foreign_cash_receipt`, `foreign_cash_payment`, `opening_foreign_cash`. New fields:
`specified_foreign_property` and `location`. Covers the strict JSONL reader, the
canonical writer and scope. Documented in the event format spec.

**D3 — translation in the engine.**
`engine.Compute` takes the `*fx.Table`. A nil table with any foreign event gives
E.R11.SERIES_MISSING. Every foreign leg is translated, and each row carries its
`Translation`. CAD paths are unchanged, and every existing fixture passes without edits.

**D4 — foreign cash pools.**
Implicit legs from trades and returns of capital; the four new events; the
insufficient-cash refusal; currency gain and loss rows.

**D5 — 39(1.1) in the year summary.** The currency block, netting, flow into rule 12,
and the Schedule 3 refusal (pending Q11).

**D6 — T1135 flag.** The running cost amount, the trigger, Part A or B, and the refusal.

**D7 — CLI.** A repeatable `-rates FILE` flag on `ledger` and `year`; a rates-files
header in both outputs; README section "Getting Bank of Canada rates", checked against a
real download. Goldens updated.

**D8 — fixtures, fuzz, docs.** The §5 fixtures. The fuzz generator gains a USD account
with a generated rates table (dates bracketed so it does not mostly hit refusals).
Invariants: cash pools never go negative, and translated CAD = rate × foreign amount on
every row. README rows to done, decision records 0027+ for the answers (0026 is the split refusal), and a self-review.

---

## 5. Fixtures

Synthetic values, as in decision 0012. Each fixture ships its own small rates file in the
Valet JSON layout. `fixture.md` gains `rates: <file>` lines. Expected values are computed
by hand from 05, not by the engine.

| Fixture | Source | Checks |
|---|---|---|
| R11-01 | 05 rule 11 example | buy 1,000 + 10 at 1.30, sell 1,200 − 10 at 1.40 → ACB 1,313, proceeds 1,680, expense 14, gain 353; USD opening pool so the cash legs balance |
| R11-02 | 05 rule 11 (preceding day) | Saturday leg between Friday and Monday observations → Friday's rate, R11.FX.PRECEDING_DAY |
| R11-03 | same | Bank holiday inside coverage → preceding business day |
| R11-04 | §1.4 | leg after the last observation → E.R11.RATE_NOT_COVERED |
| R11-05 | §1.4 | leg before the first observation → E.R11.RATE_NOT_COVERED |
| R11-06 | §1.4 | EUR trade, only an FXUSDCAD file → E.R11.SERIES_MISSING |
| R11-07 | §1.3 | two files disagree on one date → E.R11.RATE_CONFLICT |
| R11-08 | 05 rule 11 cash | opening USD at 1.25, spent at 1.30 → currency gain on the disposed USD |
| R11-09 | 05 rule 11 / 39(1.1) | currency gains 350, losses 50 → net 300, reportable 100 |
| R11-10 | 39(1.1) | net 150 → reportable 0 |
| R11-11 | 39(1.1), loss side | net −300 → reportable −100 (derived, marked) |
| R11-12 | §2.2 | USD buy with no USD held → E.R11.INSUFFICIENT_CASH |
| R11-13 | 05 rule 6 (FX) | USD return of capital translated at its own date, not the purchase date |
| R13-01 | 05 rule 13 example | foreign shares 75,000 + foreign deposits 35,000 = 110,000 → required, even though all sold by year-end |
| R13-02 | 05 rule 13 | max exactly 100,000.00 → not required |
| R13-03 | 05 rule 13 | max 250,000.00 → Part B; a variant at 249,999.99 → Part A |
| R13-04 | §3 | held security without the attribute → E.R13.SFP_UNDECLARED, rest of summary present |

New error codes: E.R11.RATES_FILE_INVALID, E.R11.RATE_NOT_COVERED, E.R11.SERIES_MISSING,
E.R11.RATE_CONFLICT, E.R11.RATE_GAP (if Q4 is approved), E.R11.INSUFFICIENT_CASH,
E.R13.SFP_UNDECLARED.
New reason codes: R11.FX.TRANSLATED, R11.FX.PRECEDING_DAY, R11.CASH.ACQUIRED,
R11.CASH.DISPOSED, R11.CASH.GAIN, R11.CASH.LOSS, R11.EXCLUSION.APPLIED,
R13.T1135.REQUIRED, R13.T1135.NOT_REQUIRED, R13.T1135.PART_B.

---

## 6. Questions

**Rates file**

- **Q1. Formats.** Accept Valet JSON only? CSV and XML carry the same data. One strict
  parser is less code and fewer ways to be wrong. Proposed: JSON only.
- **Q2. Decimal places.** Decision 0024 says "exact 4-decimal". If a Bank series is ever
  published with more places, should the engine refuse the file or use the value exactly
  as published? Proposed: use it exactly as published, up to the 8-place input limit
  (decision 0015), and refuse beyond that.
- **Q3. Store.** Keep rates files as command-line inputs only (proposed), or also import
  them into the SQLite store?
- **Q4. Gap limit.** 05 says nothing about a maximum gap. Should a gap inside coverage
  longer than N calendar days refuse, to catch truncated or edited files? The longest
  ordinary gap is around year-end holidays plus a weekend. Proposed: N = 7. Or no limit.
- **Q5. Alternative rates.** Bank of Canada only in v0.1 (proposed), with other sources
  deferred because of CRA's consistency conditions (05 Part 7 D)?
- **Q6. Committing real data.** Fixtures use synthetic rates. May `fx/testdata` hold one
  short real Valet download (about ten days) as a format check? The Bank's terms page
  does not address redistribution, so I'd like your call. Proposed: yes, with an
  attribution line, or a hand-written synthetic copy if you'd rather not.

**Rule 11**

- **Q7. Distribution FX date.** 05 rule 6 says "distribution-date rate". Is that the
  record date (which decision 0020 already uses for distributions), or should
  distribution events gain a payment date for FX?
- **Q8. Conversion cost.** For a broker conversion where both amounts are known (paid
  CAD 1,370, received US$1,000), is the USD cost the **actual CAD paid** or the
  BoC-translated amount? 05 does not say. Same question for a USD→CAD conversion's
  proceeds, and for a USD↔EUR conversion. I won't choose this one.
- **Q9. Rule 4 on cash.** Can a currency loss be a superficial loss? Applied literally,
  holding any USD at the window's end would deny almost every currency loss. 05 does not
  address it. Options: apply rule 4, refuse currency losses until decided, or report
  currency losses with no rule 4 test and a cited known limitation.
- **Q10. Mixed-currency commissions.** Refuse a CAD commission on a USD trade until an
  importer needs it (proposed)?
- **Q11. Schedule 3 line for currency gains.** Which line? I have not verified this in
  T4037 2025. Until you do, `-schedule3` is refused for affected years (proposed).
- **Q12. Pool scope.** One cash pool per taxpayer and currency across all taxable
  accounts (rule 3 averaging), as proposed? Or per account?
- **Q13. Trade date or settlement date** for the rate? Proposed: trade date, following
  decision 0007.

**Rule 13**

- **Q14. Foreign cash location.** Is USD held at a Canadian broker specified foreign
  property? 05's example says "foreign bank deposits". Proposed: only accounts the user
  marks `location: foreign` count. Please confirm against the CRA T1135 Q&A, or tell me
  the rule.
- **Q15. Business-classified foreign securities.** They are outside the capital ledger
  (rule 1) but may still be specified foreign property. Refuse the T1135 block when a
  business-classified security is marked specified foreign property (proposed)?
