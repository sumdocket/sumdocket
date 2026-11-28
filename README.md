# Sumdocket

Canadian capital gains and adjusted cost base (ACB) engine

Sumdocket is an open-source Go engine that computes adjusted cost bases and capital gains/losses for Canadian DIY investors. Every output is intended to be traceable to statute and rule citations.

## Why

Provide an auditable basis for understanding Canadian investment tax calculations.

## Status

Early development; not yet usable.

## Design principles

- Deterministic engine: the same inputs produce the same outputs.
- Event-sourced journal: calculations derive from recorded events.
- Citations on every output: link results to the applicable statutes and rules.
- Refuse to guess: missing facts stop the calculation and prompt a question.

## Roadmap

- Define the journal and calculation model.
- Implement core ACB and capital gains/loss calculations.
- Add citation-backed examples and tests.

## License

AGPL-3.0. See [LICENSE](LICENSE) for the full license text.
