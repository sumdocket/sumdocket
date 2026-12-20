# Decision records

These are the written engine-behaviour decisions required by 04 Engine Spec §2: "every
documented behaviour choice from 05 Part 7 (A-G) lives in the repo as a written decision
with rationale, not buried in code."

Every reason code whose behaviour depends on one of these decisions links to the
decision file (enforced by a test from T7 onward).

Each record says whether its choice is **statute**, **administrative practice**
(archived CRA guidance) or an **engine choice** (not law). Engine choices are
conventions the engine needs in order to be deterministic; they are never presented as
tax law.

"R-Q" numbers refer to the questions in
[docs/plan/v0.1-remainder.md](../plan/v0.1-remainder.md) §4 (answered on PR #2).

Source of decisions 0001–0018: product-owner answers on PR #1 (2026-11-28) to the
questions in [docs/plan/v0.1-breakdown.md](../plan/v0.1-breakdown.md) §4, plus the
follow-up confirmations of the open points in 0003, 0005, 0008, 0009 and 0015 (same
day). No open points remain.

| # | Decision | Plan Q | 05 / 04 ref | Kind |
|---|---|---|---|---|
| [0001](0001-v0.1-core-scope.md) | v0.1-core scope, CLI commands, pooled ledger (no lots) | Q1, Q2, Q3 | 04 §10, §12; 05 rule 3 | engine choice |
| [0002](0002-declared-spouse.md) | Minimal declared spouse instead of the full affiliate graph | Q4, Q5 | 05 rule 5, Part 7 A | engine choice (scope limit) |
| [0003](0003-superficial-loss-proration.md) | Superficial-loss partial denial and allocation among holders | Q6 | 05 rule 4, Part 7 B | administrative practice |
| [0004](0004-as-of-date-and-provisional.md) | Required as-of date; provisional results | Q7 | 05 rule 4; 04 §4 year-end | engine choice |
| [0005](0005-classification.md) | Capital/business classification input | Q8 | 05 rule 1, Part 7 A | statute requires facts; input shape is engine choice |
| [0006](0006-security-identity.md) | Security identity and ticker changes | Q9 | 05 rule 3, Part 7 A | engine choice |
| [0007](0007-recognition-date-and-ordering.md) | Trade date for recognition; same-day tie-break | Q10 | 05 Part 7 F | engine choice |
| [0008](0008-superficial-loss-acb-addition-timing.md) | When the 53(1)(f) addition appears in the ledger | Q11 | 05 rule 4 | engine choice (presentation) |
| [0009](0009-registered-repurchase-declaration.md) | Registered-plan repurchase declaration as a journal event | Q12 | 04 §5, §13; 05 rule 4 | engine choice |
| [0010](0010-oversell.md) | Selling more units than held is an error | Q13 | 05 rule 3 | engine choice |
| [0011](0011-commissions.md) | Commissions as fields on Buy/Sell | Q14 | 05 rule 2 | engine choice (representation) |
| [0012](0012-fixture-synthetic-values.md) | Synthetic fixture values | Q15 | 04 §9 | engine choice |
| [0013](0013-rule-pack-years.md) | Rule packs shipped: 2025 and 2026 | Q16 | 04 §6; 05 Part 8 | engine choice |
| [0014](0014-corrections-by-reversal.md) | Corrections are reversal events | Q17 | 04 §2 | engine choice |
| [0015](0015-exact-arithmetic-and-rounding.md) | Exact arithmetic; fractional units; display rounding | Q18, Q20 | 05 Part 7 D | engine choice (rounding is not law) |
| [0016](0016-reason-code-naming.md) | Reason-code and citation naming | Q19 | 04 §8 | engine choice |
| [0017](0017-engineering-baseline.md) | JSON Lines, modernc SQLite, module path, Go version | Q21–Q24 | 04 §10 | engine choice |
| [0018](0018-superficial-loss-refusals.md) | Superficial loss: refuse overlapping windows and business-classified units | — | 05 rule 4, Part 7 B | engine choice (refusal) |
| [0019](0019-v0.1-remainder-scope.md) | v0.1 remainder: slice order B, D, E, C; T1135 in v0.1, T5008 in v0.2; importer review flow | R-Q1, Q3, Q15, Q16 | 04 §7, §10, §12 | engine choice (scope) |
| [0020](0020-distributions.md) | Distributions: record date, per-unit ROC, DRIPs as buys, reinvestment + split as two events | R-Q4–Q7 | 05 rules 6, 7; Part 7 C, F | engine choice |
| [0021](0021-fractional-cash.md) | Cash in lieu of a fractional share: pro-rata ACB, ordinary disposition | R-Q8 | 05 rule 8 | engine choice |
| [0022](0022-loss-balances-and-opening-balances.md) | Loss balances reported not applied; attested opening pools, loss balances and foreign cash | R-Q9, Q10, Q14 | 05 rules 2, 19 | engine choice |
| [0023](0023-schedule-3-line-mapping.md) | Schedule 3 line mapping per year; 2026 export refused until verified | R-Q11 | 05 rule 20 | engine choice (refusal) |
| [0024](0024-foreign-exchange-rates.md) | FX rates from an imported file; exact 4-decimal BoC rates; engine stays offline | R-Q2, Q13 | 05 rule 11, Part 7 D | engine choice |
| [0025](0025-corporate-action-facts.md) | A corporate action is one event carrying all its facts | R-Q12 | 05 rules 9, 10, Part 7 E | engine choice (refusal) |
| [0026](0026-split-with-no-holding.md) | A split of a security nobody holds is refused | — | 05 rule 8 | engine choice (refusal) |
| [0027](0027-currency-conversion-cost.md) | Foreign currency bought or sold for CAD: actual CAD amount; foreign-to-foreign at BoC rates | D-Q8 | 05 rule 11 | engine choice (statutory reasoning) |
| [0028](0028-currency-losses-and-rule-4.md) | Currency losses not tested for superficial loss (known limitation) | D-Q9 | 05 rules 4, 11 | engine choice (known limitation) |
| [0029](0029-currency-200-exclusion.md) | The $200 currency exclusion applies to net gains and net losses | — | 05 rule 11 | statute |
| [0030](0030-t1135-flag.md) | T1135: >$100,000 cost at any time; Part B required at $250,000; currency is not the test | D-Q14 | 05 rule 13 | statute + CRA wording |
| [0031](0031-rates-file-inputs.md) | Rates file: Valet JSON only, published precision, command-line input, BoC only, real sample committed | D-Q1, Q2, Q3, Q5, Q6 | 05 rule 11, Part 7 D | engine choice |
| [0032](0032-rate-gap-limit.md) | A gap between published rates longer than 10 days refuses (measured) | D-Q4 | 05 rule 11 | engine choice (refusal) |
| [0033](0033-foreign-amount-dates.md) | Trade date for trades; payment date for distributions; ROC date a known limitation | D-Q7, Q13 | 05 rules 6, 11 | engine choice (known limitation) |
| [0034](0034-foreign-cash-pools.md) | Cash pool per taxpayer per currency; own-account transfers are not dispositions | D-Q10, Q12 | 05 rules 3, 11 | engine choice |
| [0035](0035-t1135-business-property.md) | T1135 refuses when business-classified property would count | D-Q15 | 05 rule 13 | engine choice (refusal) |
| [0036](0036-schedule-3-currency.md) | Schedule 3 2025: currency on line 6, actual proceeds, reportable excess | D-Q16 | 05 rules 11, 20 | engine choice |
| [0037](0037-business-foreign-cash.md) | A business-classified trade that moves foreign cash is refused | — | 05 rules 1, 11 | engine choice (refusal) |
| [0038](0038-t1135-inputs-and-scope.md) | T1135: when the flag appears, holdings by account, missing locations refused | D §3 | 05 rule 13 | engine choice (scope and refusals) |
| [0039](0039-rates-fetch-command.md) | An explicit `rates fetch` command downloads Bank of Canada rates; the engine stays offline | — | 05 rule 11 | engine choice (amends 0024) |
| [0040](0040-importer-workflow.md) | Importers propose events; map file; `source` provenance on events; registered rows skipped; unverified mappings labelled | E-Q1, Q4, Q11, Q13 | 04 §7; 05 rule 3 | engine choice |
| [0041](0041-questrade-format.md) | Questrade export: 14 headers, exact text cells, Transaction Date is the trade date, signed amount check, action table | E-Q2, Q3, Q6, Q13 | 05 rules 2, 11, Part 7 F | engine choice (format) |
| [0042](0042-wealthsimple-format.md) | Wealthsimple export: three header layouts, trade date incl. "executed at", activity table | E-Q1, Q3, Q3a | 05 rules 2, 11, Part 7 F | engine choice (format) |
| [0043](0043-integrated-conversion.md) | Foreign security traded in CAD: actual CAD amount; pending tax-specialist confirmation | E-Q5, Q5a | 05 rule 11 | engine choice (author guidance) |
| [0044](0044-generic-column-mapper.md) | Generic column mapper: schema file, buy/sell/skip only, commission currency flagged | E-Q7, Q12 | — | engine choice |
| [0045](0045-slip-entry.md) | T3 slip recorded without ACB effect; box 42 check flags; box 21 on line 17600 (2025); T5 to v0.2 | E-Q8, Q9, Q10 | 05 rules 6, 20, Part 7 C | engine choice |
| [0046](0046-corporate-action-events.md) | Corporate actions: security-wide per-unit events, per-taxpayer elections, attest, FMV timing, allocation percentages | C-Q2, Q3, Q4, Q9, Q10, Q12 | 05 rules 9, 10, Part 7 A, E | engine choice |
| [0047](0047-rollover-routes.md) | Routes 51, 85.1, 86, 87 and taxable exchanges; 85.1 election-out; rule 4 on taxable losses | C-Q5, Q6, Q7, Q11 | 05 rules 2, 4, 9, 20 | statute + engine choice |
| [0048](0048-elected-transfer.md) | Route 85: elected amount in statutory order, 85(1)(f)-(h) costs, loss-producing elections refused | C-Q1, Q11 | 05 rule 9E | statute + engine choice (refusal) |
| [0049](0049-spin-offs.md) | Spin-offs: 86.1 with the election; 52(2) cost and a dividend in kind without it | C-Q8, Q9 | 05 rule 10 | statute |
| [0050](0050-same-day-foreign-cash-arrivals.md) | Same-day foreign cash: arrivals (conversion from CAD, receipt, opening balance) come before the day's other events; amends 0007 point 3 | sumdocket-app#205 | 05 Part 7 F, rule 11 | engine choice |
| [0051](0051-mapped-file-formats.md) | Mapped CSV formats: declared delimiter, header row, number format and currency symbol; defaults unchanged | sumdocket-app column mapper | — | engine choice (format) |
| [0052](0052-mapped-net-check-and-times.md) | Mapped CSV: optional net amount checked exactly against amount ± commission; colons allowed in schema values, so dates may carry a time | sumdocket-app column mapper | — | engine choice (format) |

Decisions are changed by adding a new record that supersedes an old one; superseded
records stay in place with a pointer to their replacement.
