<div align="center">

<img src="docs/assets/banner.svg" alt="SumDocket: adjusted cost base and capital gains for Canadian taxable accounts" width="100%">

**Sold an ETF? See exactly how your capital gain was calculated.**

[Try the worked example](#quick-start) · [Download the CLI](https://github.com/sumdocket/sumdocket/releases) · [Go package](https://pkg.go.dev/github.com/sumdocket/sumdocket)

[![CI](https://github.com/sumdocket/sumdocket/actions/workflows/ci.yml/badge.svg)](https://github.com/sumdocket/sumdocket/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)

</div>

SumDocket tracks adjusted cost base (ACB) and calculates capital gains and losses for
Canadian taxable investment accounts. This repository contains the **open-source
calculation engine** and its **offline command-line tool**. It uses exact arithmetic,
shows the tax rule behind each calculation, and stops rather than guessing when a
required fact is missing.

In the [worked example below](#quick-start), two XEQT purchases put 150 units in the
cost pool. When you sell 75, the result is **CAD $380 in capital gains**: $2,700 in
proceeds, less $2,310 in allocated cost and $10 in selling commission. The ledger
shows how it got there.

The CLI keeps your journal in a local SQLite file. No account is required and nothing
is uploaded. The optional `sumdocket rates fetch` command downloads Bank of Canada
exchange rates.

## Why

- **Broker gain reports can miss adjustments.** A report may only see one account or
  omit return of capital and reinvested distributions. The T5008 cost box is not authoritative.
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

## The engine in use

The [SumDocket web app](https://sumdocket.com) uses this engine. The hosted app itself
is not part of this repository.

![SumDocket web app showing the calculation behind a fictional XEQT sale](docs/assets/sumdocket-app.jpg)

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
