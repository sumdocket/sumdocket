<div align="center">

# 🧮 Sumdocket

**Deterministic ACB & capital-gains tracking for Canadian taxable accounts.**

Every number traced. Every rule cited. Nothing guessed.

[![CI](https://github.com/sumdocket/sumdocket/actions/workflows/ci.yml/badge.svg)](https://github.com/sumdocket/sumdocket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/sumdocket/sumdocket.svg)](https://pkg.go.dev/github.com/sumdocket/sumdocket)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)
![Status](https://img.shields.io/badge/status-pre--release-orange)
![Go Version](https://img.shields.io/badge/go-1.27%2B-00ADD8.svg?logo=go)
![Engine dependencies](https://img.shields.io/badge/engine%20dependencies-0-brightgreen)
![Platforms](https://img.shields.io/badge/platform-macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-lightgrey)
![Data](https://img.shields.io/badge/your%20data-local%20only-2ea44f)

**Status: pre-release.** Rules 1–4, return of capital, reinvested distributions, splits, corporate rollovers and spin-offs, foreign currency, the T1135 flag, T3 slips, the loss ledger, the year summary, the 2025 Schedule 3 export and the broker importers are implemented and tested. Not ready for real filings yet.

</div>

---

## 🧾 Why

Your broker's "realized gains" report is probably wrong.

- **US-listed securities?** Each leg needs FX conversion at the right rate for its own date.
- **ETFs or mutual funds?** Return of capital, reinvested distributions and DRIPs change your ACB every year.
- **Sold at a loss and rebought within 30 days?** That's a superficial loss, and your broker won't flag it.
- **The T5008 slip is explicitly not authoritative** for cost base.

Getting it wrong means overpaying tax or getting reassessed. Getting it right by hand means a spreadsheet that fails silently.

Sumdocket gets it right, and shows its work.

## ⚙️ How it works

You keep an append-only journal of events (buys, sells, splits, distributions, ...) as strict JSONL. The engine folds it through a per-year rule pack and produces a ledger where every row carries a reason code and a citation.

```text
events.jsonl ──▶ rule pack (2025) ──▶ ledger (reason codes + citations)
                                   ├─▶ year summary
                                   ├─▶ Schedule 3 export
                                   └─▶ explain mode (planned)
```

Corrections are new events; history is never rewritten. If the engine cannot compute a number from the facts you gave it, it refuses. It never guesses.

## ✨ Features

| | |
|---|---|
| 🔒 **Local-first** | Your data lives in a SQLite file on your machine. No account, no cloud. The engine never uses the network; the only command that does is `rates fetch`, which you run yourself to download exchange rates. |
| 🧮 **Exact arithmetic** | Exact rational math end to end. No floating point, ever. |
| 📖 **Cited to the source** | Every output row carries reason codes, each citing the Income Tax Act section or CRA guidance it implements. |
| 🚫 **Refuses to guess** | Missing classification, missing FMV, ambiguous window? You get an error, not a silently wrong number. |
| 🧾 **Event-sourced** | Immutable journal; corrections are new events, never edits. |
| 🧪 **Golden fixtures** | Public worked examples with expected outputs, so anyone can verify the engine against known-correct math. |
| 📦 **Stdlib-only engine** | The computation packages (engine, rules, journal, event file, money) use only the Go standard library. For a tax engine, that is a trust feature. The local store, and therefore the CLI binary, adds one dependency: [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), a pure-Go SQLite. |

## 📐 Rules covered

Each row lists the sources its reason codes cite; the full registry, with links, is in
[`cite/testdata/registry.golden`](cite/testdata/registry.golden).

| Rule | Citation | Status |
|---|---|---|
| Classification precedes ACB | ITA 39(1), 39(4)–(6), 9 | ✅ v0.1-core |
| ACB and gain/loss, each commission counted once | ITA 54 "adjusted cost base", 53, 40(1)(a)–(b); CRA T4037 | ✅ v0.1-core |
| Identical-property pooling at average cost, oversell refusal | ITA 47(1); CRA IT-387R2 | ✅ v0.1-core |
| Per-owner, per-class pools; ticker changes | ITA 47(1); CRA IT-387R2 | ✅ v0.1-core |
| Superficial loss, ±30-day window, partial denial | ITA 54 "superficial loss", 40(2)(g)(i), 53(1)(f); CRA IT-456R para 12 | ✅ v0.1-core |
| Return of capital, ACB floor, negative box 42 | ITA 53(2)(h)(i.1), 53(2)(a)(ii), 40(3), 53(1)(a), 54; CRA "Tax treatment of mutual funds" | ✅ slice B |
| Reinvested distributions, phantom distributions, DRIPs | ITA 104(13), 104(21), 47(1) | ✅ slice B |
| Splits, consolidations, fractional cash | CRA IT-65 | ✅ slice B |
| Inclusion rate per year | ITA 38(a)–(b); Finance, Federal Tax Expenditures 2026 | ✅ slice B |
| Net-capital-loss balances (reported, not applied) | ITA 111 | ✅ slice B |
| Year summary & Schedule 3 export | ITA 40(1), 230; CRA T4037 | ✅ slice B |
| Foreign currency: each amount at its own date's Bank of Canada rate, per-currency cash pools, the $200 net exclusion | ITA 261(1), 261(2), 39(2), 39(1.1), 47(1), 54; CRA Folio S5-F4-C1; CRA T4037 | ✅ slice D |
| T1135 flag: cost amount at any time, Part A or B | ITA 233.3(1), 233.3(3); CRA "Questions and answers about Form T1135" | ✅ slice D |
| Foreign security traded in CAD (broker conversion): the CAD paid or received, pending tax-specialist confirmation | ITA 261(1); CRA Folio S5-F4-C1 paras 1.4-1.6; CRA T4037; AdjustedCostBase.ca (commentary) | ✅ slice E |
| T3 slips: box 42 checked against return-of-capital events, box 21 on its own Schedule 3 line | ITA 53(2)(h)(i.1); CRA "Tax treatment of mutual funds"; ITA 40(1), 230; CRA T4037 | ✅ slice E |
| Broker importers (Questrade, Wealthsimple, any CSV via a schema) | - (they propose events; the rules above compute) | ✅ slice E |
| Conversions, share exchanges, reorganizations and amalgamations at ACB, split by relative FMV; taxable exchanges; the 85.1 election-out | ITA 51(1), 85.1(1)–(2), (5)–(6), 86(1), 87(4), 40(1); CRA T4037 | ✅ slice C |
| Transfers to a corporation under an 85(1) election: the elected amount within its limits, costs under (f)–(h); losses refused | ITA 85(1)(a)–(c.1), (e.3), (f)–(h) | ✅ slice C |
| Foreign spin-offs: 86.1 with the taxpayer's election, otherwise FMV cost and a dividend in kind | ITA 86.1(1)–(3), 52(2) | ✅ slice C |

## 🚀 Quick start

These commands work today. It is pre-release, so flags may still change before v0.1:

```sh
go install github.com/sumdocket/sumdocket/cmd/sumdocket@latest

sumdocket init journal.db                                    # create the local journal
sumdocket load journal.db events.jsonl                       # append reviewed events
sumdocket ledger -as-of 2025-12-31 journal.db                # per-security ledger
sumdocket year -as-of 2025-12-31 -taxpayer T1 -year 2025 journal.db             # year summary
sumdocket year -as-of 2025-12-31 -taxpayer T1 -year 2025 -schedule3 journal.db

sumdocket rates fetch                                        # download Bank of Canada rates
sumdocket ledger -as-of 2025-12-31 -rates boc-fx-rates.json journal.db         # with foreign amounts

sumdocket import -format questrade -map map.txt -out proposed.jsonl Activities.xlsx   # propose, then review
```

### Importing broker exports

`sumdocket import` reads a broker export and writes **proposed** events
(`proposed.jsonl`) and a review report (`proposed.review.txt`). Nothing enters your
journal until you have checked them and run `load`. It never replaces an existing file.

- **Formats:** `questrade` (the `.xlsx` from Reports, "Export to Excel"), `wealthsimple`
  (the activities CSV), and `mapped` for any other broker's CSV, through a schema file
  you write once (see `importer/mapped`).
- **Map file:** you say which journal account and security each broker account number
  and symbol is, and which accounts are registered (their rows are skipped):

  ```
  account 11112222: A1
  account 33334444: registered
  security XEQT.TO: S1
  ```

  Missing lines are listed in the report, ready to paste.
- **Every row is accounted for:** proposed, skipped (no ACB effect, counted by code) or
  flagged with its row number for you to decide. Each proposed event records its source
  file, SHA-256 and row, so every number traces back to the broker's row.
- **Honest about evidence:** some mappings come from open-source importers and vendor
  notes rather than a real export; rows using them carry a "documented, not verified
  against a real export" note. Anonymized real exports help verify them.
- **T3 slips** are entered as `t3_slip` events (see docs/event-file-format.md). They
  change no ACB; the year summary checks box 42 against your return-of-capital events and
  reports box 21 on its own Schedule 3 line.

### Bank of Canada exchange rates

Amounts in a foreign currency are translated at the Bank of Canada's daily rate for their
own date (the trade date for trades, the payment date for distributions), or the closest
earlier day the Bank published one. The engine reads rates only from files you pass with
`-rates`; it never goes online itself.

- **`sumdocket rates fetch`** downloads the Bank's daily rates for every currency, from
  2017-01-03 to the latest business day, checks the file, and saves it as
  `boc-fx-rates.json` (use `-out` to choose another name). It prints the file's SHA-256,
  which every translated row also records, so a result can always be traced to the exact
  rates behind it.
- **Or download it yourself** from the Bank's Valet API:
  `https://www.bankofcanada.ca/valet/observations/group/FX_RATES_DAILY/json?start_date=2017-01-03`
  (JSON only, oldest first).
- The Bank publishes each business day by 16:30 ET. A trade dated after the file's last
  day is refused until you fetch again; so is a date in a period when the Bank was not
  quoting that currency.

Rates source: Bank of Canada, used under its [terms of use](https://www.bankofcanada.ca/terms/).
The Bank does not endorse this project.

Events are strict JSONL, validated on load. Every field is either a fact you attest to or a number the engine derives - never something in between.

## 🧪 Verifiability is the product

The engine's correctness claims are public:

- Every fixture under `testdata/fixtures/` is a worked example with an expected output, hand-checked against the rule and its citation.
- Every ledger row carries reason codes, and the CLI expands each one into its citations and the engine's documented decisions. A planned `explain` command will walk a number back to the events and rules that produced it.
- No AI computes your taxes. Deterministic Go code computes your taxes.

## 🗺️ Roadmap

- **v0.1** - rules 1-4 (done), distributions/splits/year-end (done), FX and the T1135 flag (done), Questrade + Wealthsimple importers and T3 slips (done), rollovers
- **v0.2** - options, worthless shares, T5008 reconciliation report, T5 slips, more brokers
- **v0.3** - gifts, death and migration, reserves, registered-account superficial-loss flows
- **Hosted** - a paid layer for convenience (import, plain-English explanations). The engine and CLI stay open source, local and free.

## 🤝 Contributing

Issues and pull requests are welcome once the repository is public. The bar for the engine is: stdlib only, exact arithmetic, every number cited, refuse rather than guess, and a golden fixture for every rule.

## ⚖️ License

[AGPL-3.0](LICENSE). The engine is and stays open source.

Sumdocket is not tax advice and is not affiliated with the CRA. Tax rules change; verify your own filings, and see a professional for your situation.
