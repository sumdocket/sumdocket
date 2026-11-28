# Sumdocket v0.1 slice D — Foreign currency and T1135: Task Breakdown

Status: **approved** (PR #5, 2026-11-28). All sixteen questions are answered and recorded
as decisions 0027–0036; where this plan and a decision record disagree, the record wins.
Tasks D1–D8 follow.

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

  Query parameters, verified live against Valet (PR #5 research pass):
  - `start_date` and `end_date`: inclusive, `YYYY-MM-DD`. These are what the README
    will tell users to set.
  - `recent`, `recent_weeks`, `recent_months` and `recent_years` exist but **cannot be
    combined** with a date range. `recent_days` is not a documented parameter.
  - `order_dir`: `asc` or `desc`. The parser does not depend on it: it requires strictly
    increasing dates (§1.2 rule 2), so a `desc` download is refused with a message
    saying to download with `order_dir=asc` or no `order_dir`.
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
   must be positive. A non-numeric, empty, zero or negative value refuses the file. It is
   used exactly as published, up to 8 decimal places; more refuses the file (decision
   0031). The Bank publishes 4, 5 or 6 places depending on the series.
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
preceding quoted day." Folio S5-F4-C1 ¶1.4 says the same: the rate quoted by the Bank of
Canada on the day, or the closest preceding day for which a rate is quoted. The engine reads "absent that day" as a gap the file **proves**
is closed: a later observation for the same series exists. That gives a sharp boundary,
per series:

| The leg's date D… | Engine does | Code |
|---|---|---|
| has an observation | uses it | R11.FX.TRANSLATED |
| has none, but an observation exists both before and after D | uses the closest preceding one (weekends, Bank holidays) | R11.FX.PRECEDING_DAY |
| falls after the series' last observation | **refuses**; today's rate may not be published yet, or the file is stale. Fix: download a newer file. | E.R11.RATE_NOT_COVERED |
| falls before the series' first observation | **refuses**; the closest preceding day is not in the file, or the currency was not yet quoted | E.R11.RATE_NOT_COVERED |
| uses a currency with no `FX<CCC>CAD` series in any file | **refuses** | E.R11.SERIES_MISSING |
| falls in a gap longer than 10 calendar days (decision 0032) | **refuses**: no rate was ordinarily quoted (the THB and MYR series had none from 2020 to April 2026), or the file was truncated or edited | E.R11.RATE_GAP |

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
- returns of capital and reinvested distributions: their **payment date**, which a
  foreign-currency distribution must carry (decision 0033). The record date still drives
  everything else (decision 0020). The return-of-capital date is a documented known
  limitation;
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
| `fx_conversion` (new) | — | one currency disposed, the other acquired. CAD↔CCC: the CAD leg is the actual CAD paid or received. CCC↔DDD: both legs translated at the BoC rate (decision 0027) |
| `foreign_cash_receipt` (new): dividend, interest, deposit | — | acquires, cost = translated amount |
| `foreign_cash_payment` (new): fee, withdrawal, spending | — | disposes, proceeds = translated amount |
| `opening_foreign_cash` (new, decision 0022 point 4) | — | opening pool: amount + attested CAD cost, first event for that currency |
| `foreign_cash_transfer` (new, decision 0034) | — | none: moves cash between the taxpayer's own accounts, which only changes T1135 location |

A disposal that exceeds the pool is refused with **E.R11.INSUFFICIENT_CASH**, in the same
way as an oversell (decision 0010). The message tells the user which conversion,
receipt or opening balance is missing. The engine never invents the cash.

A currency gain or loss is: proceeds − (pool ACB × amount ÷ pool amount). Each one is a
row with reason R11.CASH.GAIN or R11.CASH.LOSS. Rule 4 is **not** applied to currency
losses. That is a documented known limitation, cited on each currency loss row, not
settled law (decision 0028).

**Mixed-currency trades.** A commission in a currency other than the trade's is refused
(E.EVENT.INVALID) until an importer shows the case (decision 0034).

### 2.3 The $200 exclusion (ITA 39(1.1))

Per taxpayer and year, for individuals (trusts are not modelled):

- net = Σ currency gains − Σ currency losses, across all currencies;
- if |net| ≤ 200, reportable = 0;
- otherwise reportable = net − 200 for a gain, or net + 200 for a loss.

05 gives the gain-side example (350 − 50 = 300 → 100). The loss side is statutory:
39(1.1) reduces net gains by $200 and net losses by $200 for an individual other than a
trust (decision 0029). T4037 2025 says the same from the reporting side: report only a
net amount of more than $200. Securities gains are never part of this netting.

`YearSummary` gains a `currency` block: gains, losses, net, excluded and reportable, each
cited. Reportable currency gain or loss flows into net capital gain and the inclusion
rate (rule 12).

**Schedule 3 line (Q11), 2025:** T4037 2025 lists foreign currencies under "Bonds,
debentures, promissory notes, and other similar properties (line 6)", entered with
proceeds on **line 15199** and gain or loss on **line 15300**. So the 2025 rule pack gains
a second section next to 13199/13200. Two things are still open:

- **The proceeds figure (decision 0036):** line 15199 is the year's total CAD proceeds
  of currency dispositions, and line 15300 the reportable amount after the $200
  exclusion. A year whose currency net is within ±$200 has nothing to report on line 6.
  How the $200 relief appears on the physical form is still unknown, so the summary flags
  it as an open form-mapping question.
- **2026:** no 2026 guide or schedule was found, so 2026 stays refused (decision 0023).

I read T4037 2025, not the 5000-S3 form itself. The schedule page did not load from here
(only the search result did); the line numbers come from the guide.

---

## 3. Rule 13 model (T1135 flag)

Per taxpayer and year (decision 0030):

- **Specified foreign property cost amount at any time.** Recompute the aggregate after
  every event in the year, then take the maximum and the date it was first reached.
- **Trigger:** max **> 100,000.00**. Exactly 100,000 does not trigger (ITA 233.3; CRA:
  "more than $100,000").
- **Form part:** CRA's wording has two tiers. Part A is for a total cost of more than
  $100,000 "but less than $250,000" throughout the year. Part B applies to a total cost of
  "$250,000 or more" at any time, and is then **required**. Below $250,000, the taxpayer
  may choose either part. So the output is `B required` (max ≥ 250,000.00) or `A or B`,
  never a bare "Part A".
- Market value plays no part (05 rule 13).

Which property is specified foreign property needs facts the engine cannot infer. The
CRA pages read for this plan settle its shape:

- **Currency is not the test.** "The currency of a property does not determine whether it
  is a specified foreign property" (CRA T1135 Q&A). Funds count when "situated,
  deposited or held outside Canada". USD cash at a Canadian broker is therefore not
  specified foreign property merely for being USD (decision 0030).
- **Shares of non-resident corporations count** "regardless of whether the shares are
  held through a broker". Canadian custody only allows aggregate reporting (category 7);
  it is not an exemption.
- **Shares of Canadian corporations held outside Canada count too.** So location
  matters for securities as well as cash.
- **Not foreign property:** a Canadian mutual fund trust, even one investing abroad;
  holdings in an RRSP or TFSA; property used or held exclusively in an active business;
  personal-use property; foreign-affiliate shares.

So the model has two user-attested inputs:

- `define_security` gains `specified_foreign_property: true|false`: is the security
  itself foreign property wherever it is held (a non-resident corporation's shares, a
  non-resident fund)?
- `define_account` gains `location: canada|foreign`. Everything held in a `foreign`
  account counts, cash and securities alike, including Canadian shares.

Cost amount = Σ over specified-foreign-property security pools of their ACB, plus, for
units of other securities in `foreign` accounts, their share of the pool's ACB (units in
the account × pool ACB ÷ pool units), plus the cash pool's ACB share for cash in
`foreign` accounts, the same way.
- If any security held during the year lacks the attribute, the T1135 block is refused
  with **E.R13.SFP_UNDECLARED**, naming the securities. The rest of the summary still
  computes.
- If a business-classified security would count, the T1135 block is refused with
  **E.R13.BUSINESS_PROPERTY** (decision 0035).

Output: `YearSummary.t1135` = {max_cost_amount, first_reached, required, part}, where
part is `B required` or `A or B`. Reasons: R13.T1135.REQUIRED or R13.T1135.NOT_REQUIRED,
plus R13.T1135.PART_B_REQUIRED where it applies. It is a flag and a figure, not the form. Per decision 0019, the T1135 report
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
`foreign_cash_receipt`, `foreign_cash_payment`, `opening_foreign_cash`,
`foreign_cash_transfer`. New fields: `specified_foreign_property`, `location`, and
`payment_date` on `reinvested_distribution`. `payment_date` is required on
foreign-currency distributions (decision 0033). Covers the strict JSONL reader, the
canonical writer and scope. Documented in the event format spec.

**D3 — translation in the engine.**
`engine.Compute` takes the `*fx.Table`. A nil table with any foreign event gives
E.R11.SERIES_MISSING. Every foreign leg is translated, and each row carries its
`Translation`. CAD paths are unchanged, and every existing fixture passes without edits.

**D4 — foreign cash pools.**
Implicit legs from trades and returns of capital; the four new events; the
insufficient-cash refusal; currency gain and loss rows.

**D5 — 39(1.1) in the year summary.** The currency block, netting, flow into rule 12,
the 2025 line 6 section (15199/15300) in the rule pack, and the Schedule 3 refusal for
years with reportable currency gain or loss
(pending Q16).

**D6 — T1135 flag.** The running cost amount (including units and cash in `foreign`
accounts), the trigger, `B required` or `A or B`, and the refusal.

**D7 — CLI.** A repeatable `-rates FILE` flag on `ledger` and `year`; a rates-files
header in both outputs; README section "Getting Bank of Canada rates", checked against a
real download. Goldens updated.

**D8 — fixtures, fuzz, docs.** The §5 fixtures. The fuzz generator gains a USD account
with a generated rates table (dates bracketed so it does not mostly hit refusals).
Invariants: cash pools never go negative, and translated CAD = rate × foreign amount on
every row. README rows to done, and a self-review.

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
| R11-11 | 39(1.1), loss side (decision 0029) | net −300 → reportable −100 |
| R11-12 | §2.2 | USD buy with no USD held → E.R11.INSUFFICIENT_CASH |
| R11-14 | decision 0027 | buy US$1,000 for C$1,370 at a broker → USD cost 1,370, not the BoC-translated amount; then spend the USD on a trade → currency gain against 1,370 |
| R11-15 | decision 0028 | currency loss with USD still held at the window's end → loss allowed in full, known-limitation reason cited |
| R11-16 | decision 0036 | 2025 year with currency net within ±200 → Schedule 3 gives 13199/13200 only |
| R11-17 | decision 0036 | 2025 year with reportable currency gain → 15199 = total currency proceeds, 15300 = net − 200 |
| R11-18 | decision 0033 | USD return of capital with record and payment dates on different rates → payment-date rate; missing payment_date → E.EVENT.INVALID |
| R11-19 | decision 0032 | leg inside a gap of 11+ days between observations → E.R11.RATE_GAP; a 5-day Christmas gap → preceding day |
| R11-20 | decision 0034 | transfer between own accounts → no gain, no rate; to another taxpayer's account → E.EVENT.INVALID |
| R11-13 | 05 rule 6 (FX); decision 0033 | USD return of capital translated at its own (payment) date, not the purchase date. Assumes a genuine Canadian-tax return of capital |
| R13-01 | 05 rule 13 example | foreign shares 75,000 + foreign deposits 35,000 = 110,000 → required, even though all sold by year-end |
| R13-02 | 05 rule 13 | max exactly 100,000.00 → not required |
| R13-03 | 05 rule 13; CRA Part A/B wording | max 250,000.00 → `B required`; a variant at 249,999.99 → `A or B` |
| R13-04 | §3 | held security without the attribute → E.R13.SFP_UNDECLARED, rest of summary present |
| R13-05 | decision 0030 | Canadian shares (`specified_foreign_property: false`) held in a `foreign` account count toward cost amount; the same shares in a `canada` account do not |
| R13-06 | decision 0030 | USD cash in a `canada` account does not count; in a `foreign` account it does |
| R13-07 | decision 0035 | business-classified security marked foreign property → E.R13.BUSINESS_PROPERTY; rest of summary present |
| R13-08 | decision 0034 | `foreign_cash_transfer` from a `canada` to a `foreign` account raises the cost amount with no currency gain |

**As built.** R11-16 and R11-17 are covered by R11-10 (net within ±$200, no line 6) and
R11-09 (15199 = $1,600, 15300 = $100), so they are not separate fixtures. R11-20 is split
into R11-20a and R11-20b. R13-06 to R13-08 (cash location, business property, transfers
between locations) are engine tests in `engine/t1135_test.go`, together with the
$249,999.99 case of R13-03 and the account-overdraw refusal (decision 0038).

New error codes: E.R11.RATES_FILE_INVALID, E.R11.RATE_NOT_COVERED, E.R11.SERIES_MISSING,
E.R11.RATE_CONFLICT, E.R11.RATE_GAP, E.R11.INSUFFICIENT_CASH,
E.R13.SFP_UNDECLARED, E.R13.BUSINESS_PROPERTY; added while building: E.R11.BUSINESS_FOREIGN_CASH
(decision 0037), E.R13.LOCATION_UNDECLARED and E.R13.ACCOUNT_OVERDRAWN (decision 0038).
New reason codes: R11.FX.TRANSLATED, R11.FX.PRECEDING_DAY, R11.CASH.ACQUIRED,
R11.CASH.DISPOSED, R11.CASH.GAIN, R11.CASH.LOSS, R11.EXCLUSION.APPLIED,
R13.T1135.REQUIRED, R13.T1135.NOT_REQUIRED, R13.T1135.PART_B_REQUIRED,
R11.CASH.RULE4_NOT_APPLIED (decision 0028), R11.FX.ROC_DATE_LIMITATION (decision 0033).

---

## 6. Questions

All answered (PR #5, 2026-11-28). Answers: Q1, Q2, Q3, Q5, Q6 → 0031; Q4 → 0032; Q7, Q13 →
0033; Q8 → 0027; Q9 → 0028; Q10, Q12 → 0034; Q11, Q16 → 0036; Q14 → 0030; Q15 → 0035.
The questions are kept below as asked.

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

- **Q7. Distribution FX date. Still open.** 05 rule 6 says "distribution-date rate".
  Folio S5-F4-C1 ¶1.3/¶1.8 says "the day on which the relevant amount arises" but does
  not say when a distribution arises. T4037 2025 is silent. Record date (as in decision
  0020), or a payment date on distribution events?
- **Q8. Conversion cost. Settled (decision 0027):** actual CAD paid or received on a
  CAD↔CCC conversion; both legs translated on CCC↔DDD. Folio S5-F4-C1 does not address
  conversions, so the record rests on ITA 54 and 261(2)(b) plus commentary, and says
  so.
- **Q9. Rule 4 on cash. Settled (decision 0028):** report currency losses with no rule
  4 test, cited as a documented known limitation.
- **Q10. Mixed-currency commissions.** Refuse a CAD commission on a USD trade until an
  importer needs it (proposed)?
- **Q11. Schedule 3 line for currency gains. Answered for 2025:** line 6, 15199/15300
  (T4037 2025). 2026 stays refused. See Q16 for what is still missing.
- **Q12. Pool scope.** One cash pool per taxpayer and currency across all taxable
  accounts (rule 3 averaging), as proposed? Or per account?
- **Q13. Trade date or settlement date** for the rate? Proposed: trade date, following
  decision 0007.

**Rule 13**

- **Q14. Foreign cash location. Settled (decision 0030):** currency is not the test;
  `location` on the account and `specified_foreign_property` on the security, both
  user-attested. Location also applies to securities (Canadian shares held outside
  Canada).
- **Q15. Business-classified foreign securities.** They are outside the capital ledger
  (rule 1), but CRA excludes only property "used or held exclusively in carrying on an
  active business". A trading account is not obviously that. Refuse the T1135 block
  when a business-classified security would otherwise count (proposed)?
- **Q16. Line 15199 for currency.** T4037 2025 puts foreign currency on line 6 and says
  to report only a net amount above $200, but gives no proceeds figure for it. What goes
  on 15199: the total CAD proceeds of the year's currency dispositions, or 0 with the
  reportable amount on 15300 (as decision 0023 does for a return-of-capital excess)? I
  won't choose this one; `-schedule3` stays refused for affected years until you
  answer.
