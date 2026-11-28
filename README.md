# Sumdocket

Canadian capital gains and adjusted cost base (ACB) engine

Sumdocket is an open-source Go engine that computes adjusted cost bases and capital
gains/losses for Canadian DIY investors. Every number it produces carries a reason code
and a citation to the statute or CRA source it implements, so you can check it instead of
trusting it.

## Status

**v0.1-core, not yet for tax filing.** The engine implements four rules from the
project's tax rule inventory:

1. Capital/business classification is a user input and is never inferred.
2. ACB and gain/loss, including commissions (ITA 54, 53, 40(1)).
3. Identical-property pooling at average cost across taxable accounts (ITA 47(1)).
4. Superficial losses, including partial denial, a declared spouse, registered-plan
   repurchases and provisional results while a window is open (ITA 54, 40(2)(g)(i),
   53(1)(f)).

Not yet supported, and refused with an explicit error rather than mis-treated: foreign
currency, return of capital, DRIPs, splits and other corporate actions, options,
registered-account tracking, broker imports and tax-year summaries. The rules have not
yet been reviewed by a Canadian tax professional.

## Design principles

- **Deterministic:** the same journal and as-of date always give the same output. The
  engine never reads the clock or the network.
- **Event-sourced:** an append-only journal of your events is the only source of truth.
  Corrections are new reversal events, never edits.
- **Citations on every output:** each ledger row lists reason codes, and each code maps
  to its ITA section or CRA source.
- **Refuses to guess:** missing or ambiguous facts stop the calculation with a named
  error. Where the law leaves a choice open, the engine's choice is written down in
  [docs/decisions](docs/decisions/README.md).

## Quick start

```sh
go install github.com/sumdocket/sumdocket/cmd/sumdocket@latest

sumdocket init journal.db
sumdocket load journal.db events.jsonl
sumdocket ledger -as-of 2025-12-31 journal.db
sumdocket year -as-of 2025-12-31 -taxpayer T1 -year 2025 journal.db
```

Events are plain JSON Lines; see [docs/event-file-format.md](docs/event-file-format.md).
The ledger shows one table per security and taxpayer, with running units and ACB, gains
and losses, superficial-loss denials, and a legend linking every reason code to its
source. The journal is a single local SQLite file, and nothing leaves your machine.

## Verify it yourself

[testdata/fixtures](testdata/fixtures/README.md) holds worked examples: input events plus
the exact expected ledger, each traced to its source. `go test ./...` runs them all. If
you think one is wrong, please open an issue.

## License

AGPL-3.0. See [LICENSE](LICENSE) for the full license text.
