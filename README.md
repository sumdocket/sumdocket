<div align="center">

<img src="docs/assets/banner.svg" alt="sumdocket: ACB and capital gains, offline-first, exact arithmetic. Every number traced to the Income Tax Act." width="100%">

**Offline-first ACB and capital-gains engine for Canadian taxable accounts.**

Your data stays on your machine. Every number traced. Every rule cited. Nothing guessed.

[![CI](https://github.com/sumdocket/sumdocket/actions/workflows/ci.yml/badge.svg)](https://github.com/sumdocket/sumdocket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/sumdocket/sumdocket.svg)](https://pkg.go.dev/github.com/sumdocket/sumdocket)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)
![Status](https://img.shields.io/badge/status-in_production-green)
[![Use it online at sumdocket.com](https://img.shields.io/badge/use_it_online-sumdocket.com-0c2d3a)](https://sumdocket.com)

### Prefer a website to a command line? [Use SumDocket online →](https://sumdocket.com)

The same engine, in your browser, in English or French. Nothing to install.

</div>

Sumdocket computes adjusted cost base (ACB), capital gains and losses, and the Schedule 3
figures for Canadian investors, from a journal of your transactions. This repository is
the engine and its offline command-line tool, which runs entirely on your computer: the
journal is a local SQLite file, there is no account, and nothing is uploaded. The only
command that uses the network is `rates fetch`, which downloads Bank of Canada exchange
rates when you run it.

**Status: in production.** The calculations are tested against public worked examples.
Check the results before you file.

## SumDocket, the hosted app

[![SumDocket in the browser: an XEQT holding with a sale opened to its working, sample data](docs/assets/sumdocket-app.jpg)](https://sumdocket.com)

[**SumDocket**](https://sumdocket.com) is this engine as a website for Canadian investors,
live since December 4, 2026. It runs the same rules, with nothing to install:

- **Import your broker's file:** Questrade activity (.xlsx), Wealthsimple activities
  (.csv or .xlsx), or another broker's .csv whose columns you choose.
- **See why every number is what it is:** each figure opens to its working and the rule
  behind it.
- **Answer only what the engine needs:** it asks when a fact only you know is missing,
  instead of guessing.
- **Get your Schedule 3 figures,** ready to copy or download, in English or French.
- **Keep control of your records:** it keeps the trades read from your file, not the
  file itself. Export or delete everything at any time. No ads, and your records are
  never sold or used to train models.

**[Start free at sumdocket.com →](https://sumdocket.com)**

| | [sumdocket.com](https://sumdocket.com) | This repository |
|---|---|---|
| How you use it | In your browser | On the command line |
| Setup | Sign up | Download a binary or build with Go |
| Where your records live | In your SumDocket account, on its servers | A SQLite file on your computer |
| Broker files | Questrade, Wealthsimple, any broker's CSV | The same importers, through `sumdocket import` |
| Language | English and French | English |
| Best for | Getting your figures without setup | Offline use, scripting, and checking the rules |

## Why

- **Broker gain reports are often wrong.** They see one account, miss return of capital
  and reinvested distributions, and the T5008 cost box is not authoritative.
- **US-listed securities** need each amount converted at the Bank of Canada rate for its
  own date.
- **Superficial losses** (selling at a loss and rebuying within 30 days, including by a
  spouse) are not flagged by brokers.

## Install

Download the archive for your system from
[GitHub Releases](https://github.com/sumdocket/sumdocket/releases), check it against
`SHA256SUMS` ([how to verify](docs/releasing.md#verifying-a-release)), and put
`sumdocket` on your `PATH`. Builds are provided for Linux, macOS and Windows, on x86-64
and ARM. No Go installation is needed.

macOS binaries are not notarized yet. After extracting, clear the quarantine flag with
`xattr -d com.apple.quarantine sumdocket`.

To build from source, with Go 1.27 or later:

```sh
git clone https://github.com/sumdocket/sumdocket
cd sumdocket
go build ./cmd/sumdocket
```

Or with `go install github.com/sumdocket/sumdocket/cmd/sumdocket@latest`.
`sumdocket version` shows which version and rule packs you have.

## Quick start

A small journal ships in this repository at
[`examples/quickstart/events.jsonl`](examples/quickstart/events.jsonl): two buys and a
sale of an ETF. From a clone (or with that file downloaded; use `./sumdocket` if you built
it in the clone):

```sh
sumdocket init journal.db
sumdocket load journal.db examples/quickstart/events.jsonl
sumdocket ledger -as-of 2025-12-31 journal.db
sumdocket year -as-of 2025-12-31 -taxpayer T1 -year 2025 journal.db
```

The ledger pools both buys at average cost and allocates ACB to the units sold, with
the reason codes behind every row:

```text
T1  XEQT (XEQT)  units 75  ACB 2310.00
  seq  date        event  units  ACB change  units after  ACB after  gain/loss  ...  reasons
  5    2025-02-03  buy    +100   3010.00     100          3010.00               ...  R01.CLASS.CAPITAL R02.ACB.ACQUISITION_COST R03.POOL.ADD
  6    2025-05-12  buy    +50    1610.00     150          4620.00               ...  R01.CLASS.CAPITAL R02.ACB.ACQUISITION_COST R03.POOL.ADD
  7    2025-10-06  sell   -75    -2310.00    75           2310.00    380.00     ...  R01.CLASS.CAPITAL R02.GAIN.DISPOSITION R03.POOL.ALLOCATE
```

Below the table, each reason code is expanded into the Income Tax Act section or CRA
guidance it implements. The year summary gives the totals, the taxable capital gain and
the Schedule 3 lines.

## Commands

| Command | What it does |
|---|---|
| `sumdocket init <db>` | Create a journal |
| `sumdocket load <db> <events.jsonl>` | Append events ([format](docs/event-file-format.md)) |
| `sumdocket ledger -as-of DATE <db>` | Per-security ledger with reason codes |
| `sumdocket year -as-of DATE -taxpayer ID -year YYYY [-schedule3] <db>` | Year summary, or the Schedule 3 lines alone |
| `sumdocket import -format questrade\|wealthsimple\|mapped ...` | Propose events from a broker export, for review ([guide](docs/importing.md)) |
| `sumdocket rates fetch` | Download Bank of Canada rates; pass them with `-rates` ([guide](docs/exchange-rates.md)) |
| `sumdocket version` | Version, commit and the tax years the binary has rules for |

## What it covers

- ACB pooled at average cost across taxable accounts, per owner (registered accounts are
  not tracked)
- Superficial losses, including a spouse's purchases and registered-plan repurchases
- Return of capital, reinvested distributions, DRIPs, splits and cash in lieu
- Foreign currency at Bank of Canada rates, foreign cash as property, and the T1135 flag
- Corporate actions: conversions, share exchanges, reorganizations, amalgamations,
  section 85 transfers and spin-offs
- T3 slips checked against your return-of-capital events
- Year summary with loss balances and the 2025 Schedule 3 lines
- Importers for Questrade, Wealthsimple and any CSV through a schema

The full list, with the statute and CRA sources for each rule and the known limitations,
is in [docs/rules.md](docs/rules.md).

## Design principles

- **Offline-first.** Your journal and results never leave your machine.
- **Exact arithmetic.** Rational numbers end to end; no floating point.
- **Every number cited.** Each ledger row carries reason codes that resolve to the law
  or CRA guidance behind it, and to the engine's [decision records](docs/decisions/).
- **Refuses rather than guesses.** A missing classification, FMV or declaration stops the
  calculation with an error instead of producing a plausible wrong number.
- **Append-only journal.** Corrections are new events; history is never edited.
- **Minimal dependencies.** The engine uses only the Go standard library; the CLI adds
  one, a pure-Go SQLite.

## Verifying it

Every fixture in [`testdata/fixtures/`](testdata/fixtures/) is a small journal with the
exact output the engine must produce, written by hand from the rule and its source. The
[fixtures guide](testdata/fixtures/README.md) explains how to check one yourself, and
`go test ./...` runs them all. If you think a fixture is wrong, please open an issue.

## Roadmap

What changed in each release is in the [changelog](CHANGELOG.md).

- **v0.1** (released December 5, 2026): the rules above
- **v0.2** (released December 13, 2026): historical replay for trades from 2020 through
  2024, and a 2027 preview pack for the year boundary
- **v0.3** (released December 15, 2026): foreign cash arriving on a date counts before
  that day's other events
- **Planned:** options, worthless shares, T5008 reconciliation, T5 slips, more brokers;
  gifts, death and emigration, reserves, registered-account superficial-loss flows

## Contributing

Issues and pull requests are welcome. Engine changes need exact arithmetic, a citation
for every number, a refusal rather than a guess, and a golden fixture for every rule.

Every commit must be signed off under the [Developer Certificate of
Origin](https://developercertificate.org/) (`git commit -s`), and first-time contributors
sign the [Contributor License Agreement](CLA.md) once. Details are in
[CONTRIBUTING.md](CONTRIBUTING.md).

## License

[AGPL-3.0](LICENSE).

Sumdocket is not tax advice and is not affiliated with the Canada Revenue Agency. Tax
rules change; verify your own filings, and consult a professional for your situation.
