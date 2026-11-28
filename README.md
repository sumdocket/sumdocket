<div align="center">

# 🧮 Sumdocket

**Deterministic ACB & capital-gains tracking for Canadian taxable accounts.**

Every number traced. Every rule cited. Nothing guessed.

[![CI](https://github.com/sumdocket/sumdocket/actions/workflows/ci.yml/badge.svg)](https://github.com/sumdocket/sumdocket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/sumdocket/sumdocket.svg)](https://pkg.go.dev/github.com/sumdocket/sumdocket)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)
![Status](https://img.shields.io/badge/status-pre--release-orange)
![Go Version](https://img.shields.io/badge/go-1.27%2B-00ADD8.svg?logo=go)
![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)
![Platforms](https://img.shields.io/badge/platform-macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-lightgrey)
![Data](https://img.shields.io/badge/your%20data-local%20only-2ea44f)

**Status: pre-release.** The v0.1 core engine is merged and green. Distributions, splits and the year summary are in active development. Not ready for real filings yet.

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
                                   └─▶ explain mode
```

Corrections are new events; history is never rewritten. If the engine cannot compute a number from the facts you gave it, it refuses. It never guesses.

## ✨ Features

| | |
|---|---|
| 🔒 **Local-first** | Your data lives in a SQLite file on your machine. No account, no cloud, no network. |
| 🧮 **Exact arithmetic** | Exact rational math end to end. No floating point, ever. |
| 📖 **Cited to the Act** | Every output row carries a reason code and an Income Tax Act citation. |
| 🚫 **Refuses to guess** | Missing classification, missing FMV, ambiguous window? You get an error, not a silently wrong number. |
| 🧾 **Event-sourced** | Immutable journal; corrections are new events, never edits. |
| 🧪 **Golden fixtures** | Public worked examples with expected outputs, so anyone can verify the engine against known-correct math. |
| 📦 **Zero-dependency engine** | Standard library only. For a tax engine, that is a trust feature. |

## 📐 Rules covered

| Rule | Citation | Status |
|---|---|---|
| Classification precedes ACB | ITA 54, 230 | ✅ v0.1-core |
| ACB pooling, average cost, oversell refusal | ITA 47, 52, 53 | ✅ v0.1-core |
| Per-owner, per-class pools; ticker changes | ITA 47, 54 | ✅ v0.1-core |
| Superficial loss, ±30-day window | ITA 53(1)(c) | ✅ v0.1-core |
| Return of capital, ACB floor, negative box 42 | ITA 53(2)(h) | 🚧 slice B |
| Reinvested distributions, phantom distributions, DRIPs | ITA 104(13), 52 | 🚧 slice B |
| Splits, consolidations, fractional cash | CRA IT-65 | 🚧 slice B |
| Inclusion rate per year | ITA 38 | 🚧 slice B |
| Net-capital-loss ledger | ITA 111 | 🚧 slice B |
| Year summary & Schedule 3 export | ITA 40(1), 230 | 🚧 slice B |
| Foreign currency, per-currency cash ledgers | ITA 261, 39(1.1) | 📅 slice D |
| T1135 flag | ITA 233.3 | 📅 slice D |
| Corporate rollovers & spin-offs | ITA 51, 85, 85.1, 86, 86.1, 87 | 📅 slice C |
| Broker importers (Questrade, Wealthsimple) | - | 📅 slice E |

## 🚀 Quick start

Planned v0.1 interface (pre-release, so treat this as the shape, not a promise):

```sh
go install github.com/sumdocket/sumdocket/cmd/sumdocket@latest

sumdocket init journal.db                                    # create the local journal
sumdocket load journal.db events.jsonl                       # append reviewed events
sumdocket ledger -as-of 2025-12-31 journal.db                # per-security ledger
sumdocket year -as-of 2025-12-31 -taxpayer T1 -year 2025 journal.db             # year summary
sumdocket year -as-of 2025-12-31 -taxpayer T1 -year 2025 -schedule3 journal.db
```

Events are strict JSONL, validated on load. Every field is either a fact you attest to or a number the engine derives - never something in between.

## 🧪 Verifiability is the product

The engine's correctness claims are public:

- Every fixture under `testdata/fixtures/` is a worked example with an expected output, hand-checked against the rule and its citation.
- Every ledger row carries a reason code; `explain` walks a number back to the events and rules that produced it.
- No AI computes your taxes. Deterministic Go code computes your taxes.

## 🗺️ Roadmap

- **v0.1** - rules 1-4 (merged), distributions/splits/year-end (in progress), FX, rollovers, Questrade + Wealthsimple importers
- **v0.2** - T5008 reconciliation report, more brokers, registered-account views
- **Hosted** - a paid layer for convenience (import, plain-English explanations). The engine and CLI stay open source, local and free.

## 🤝 Contributing

Issues and pull requests are welcome once the repository is public. The bar for the engine is: stdlib only, exact arithmetic, every number cited, refuse rather than guess, and a golden fixture for every rule.

## ⚖️ License

[AGPL-3.0](LICENSE). The engine is and stays open source.

Sumdocket is not tax advice and is not affiliated with the CRA. Tax rules change; verify your own filings, and see a professional for your situation.
