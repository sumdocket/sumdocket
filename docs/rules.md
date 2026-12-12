# Rules covered

Every rule Sumdocket applies, with the sources its reason codes cite. Each ledger row
names its reason codes, and the CLI expands each code into these citations and the
engine's decision records. The full registry, with links, is in
[`cite/testdata/registry.golden`](../cite/testdata/registry.golden); the decisions are in
[`decisions/`](decisions/).

| Rule | Sources cited |
|---|---|
| Classification precedes ACB | ITA 39(1), 39(4)–(6), 9 |
| ACB and gain/loss, each commission counted once | ITA 54 "adjusted cost base", 53, 40(1)(a)–(b); CRA T4037 |
| Identical-property pooling at average cost, oversell refusal | ITA 47(1); CRA IT-387R2 |
| Per-owner, per-class pools; ticker changes | ITA 47(1); CRA IT-387R2 |
| Superficial loss, ±30-day window, partial denial | ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f); CRA IT-456R para 12 |
| Return of capital, ACB floor, negative box 42 | ITA 53(2)(h)(i.1), 53(2)(a)(ii), 40(3), 53(1)(a), 54; CRA "Tax treatment of mutual funds" |
| Reinvested distributions, phantom distributions, DRIPs | ITA 104(13), 104(21), 47(1) |
| Splits, consolidations, fractional cash | CRA IT-65 |
| Inclusion rate per year | ITA 38(a)–(b); Finance, Federal Tax Expenditures 2026 |
| Net-capital-loss balances (reported, not applied) | ITA 111 |
| Year summary & Schedule 3 export | ITA 40(1), 230; CRA T4037 |
| Foreign currency: each amount at its own date's Bank of Canada rate, per-currency cash pools, the $200 net exclusion | ITA 261(1), 261(2), 39(2), 39(1.1), 47(1), 54; CRA Folio S5-F4-C1; CRA T4037 |
| T1135 flag: cost amount at any time, Part A or B | ITA 233.3(1), 233.3(3); CRA "Questions and answers about Form T1135" |
| Foreign security traded in CAD (broker conversion): the CAD paid or received, pending tax-specialist confirmation | ITA 261(1); CRA Folio S5-F4-C1 paras 1.4-1.6; CRA T4037; AdjustedCostBase.ca (commentary) |
| T3 slips: box 42 checked against return-of-capital events, box 21 on its own Schedule 3 line | ITA 53(2)(h)(i.1); CRA "Tax treatment of mutual funds"; ITA 40(1), 230; CRA T4037 |
| Broker importers (Questrade, Wealthsimple, any CSV via a schema) | - (they propose events; the rules above compute) |
| Conversions, share exchanges, reorganizations and amalgamations at ACB, split by relative FMV; taxable exchanges; the 85.1 election-out | ITA 51(1), 85.1(1)–(2), (5)–(6), 86(1), 87(4), 40(1); CRA T4037 |
| Transfers to a corporation under an 85(1) election: the elected amount within its limits, costs under (f)–(h); losses refused | ITA 85(1)(a)–(c.1), (e.3), (f)–(h) |
| Foreign spin-offs: 86.1 with the taxpayer's election, otherwise FMV cost and a dividend in kind | ITA 86.1(1)–(3), 52(2) |

## Known limitations

Where the engine cannot see a fact it needs, it refuses rather than guesses. The main
cases are recorded in the decisions:

- Registered accounts (TFSA, RRSP, RRIF) are out of scope for v0.1: defining one is
  refused with `E.SCOPE.UNSUPPORTED_EVENT`. Only a registered-plan repurchase you declare
  enters the superficial-loss test. Full registered-account tracking is planned for
  v0.3.
- Gift portions to related persons on rollovers (ITA 51(2), 86(2), 87(4)(c)-(e)) are not
  modelled; the event's `attest` confirms none applies (decision 0047).
- Eligibility for the 86.1 spin-off election is attested, not checked (decision 0049).
- An 85(1) transfer at a loss is refused (decision 0048).
- A loss whose superficial-loss window contains a corporate action replacing reacquired
  shares is refused: substituted property is not traced (decision 0047).
- Broker-integrated currency conversion (CAD paid for a foreign security) uses the actual
  CAD amount, pending a tax specialist's confirmation (decision 0043).
- Trades dated from 2020 through 2026 use the shared rules. Trade dates outside
  the installed packs still fail with `E.PACK.NOT_FOUND` (decision 0013).
- The 2027 preview uses the same parameters to exercise year-end replay.
  Year summaries stay provisional even after 2027 ends. Verify the rules and
  effective dates before using these results for filing.
- Only 2025 has verified Schedule 3 lines. Other years have no line mapping
  and `-schedule3` refuses the export (decision 0023).
