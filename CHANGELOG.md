# Changelog

All notable changes to Sumdocket are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html). Before 1.0, a minor version
may change the event-file format; such changes are always listed under **Breaking**,
because a journal written for an older format stops loading until it is updated.

How releases are made and verified: [docs/releasing.md](docs/releasing.md).

## [Unreleased]

The first release, planned as v0.1.0.

### Added

- **Event journal:** a strict JSON Lines event file
  ([format](docs/event-file-format.md)), stored in a local SQLite journal with a SHA-256
  hash chain; corrections are reversal events, never edits.
- **Engine:** exact rational arithmetic; every ledger row carries reason codes that
  resolve to Income Tax Act sections, CRA guidance and the engine's decision records;
  missing or ambiguous facts stop the calculation with an error.
- **Rules:** classification as capital or business; ACB and gains with each commission
  counted once; identical-property pooling across accounts per owner; superficial
  losses, including a spouse's purchases and registered-plan repurchases; return of
  capital, reinvested distributions and DRIPs; splits, consolidations and cash in lieu;
  per-year inclusion rate; net-capital-loss balances.
- **Foreign currency:** each amount at the Bank of Canada rate for its own date, foreign
  cash as property with its own ACB, the $200 net exclusion, and broker-integrated
  conversions at the actual CAD amount (pending a tax specialist's confirmation,
  decision 0043).
- **Corporate actions:** conversions (ITA 51), share exchanges (85.1), reorganizations of
  capital (86), amalgamations (87), section 85 transfers, taxable exchanges, the 85.1
  election-out, and foreign spin-offs with or without the 86.1 election.
- **Reports:** per-security ledger, year summary, 2025 Schedule 3 lines, the T1135 flag,
  T3 slip checks, and dividends in kind from non-elected spin-offs.
- **Importers:** Questrade and Wealthsimple exports and any CSV through a schema, each
  proposing events with their source row for review before loading.
- **CLI:** `init`, `load`, `ledger`, `year`, `rates fetch`, `import` and `version`.
- **Golden fixtures:** public worked examples with exact expected output for every rule.

### Known limitations

Recorded in the [decision records](docs/decisions/): gift
portions on rollovers, 86.1 eligibility (attested, not checked), loss-producing section
85 transfers (refused), substituted property in superficial-loss windows (refused), and
the 2026 Schedule 3 lines (waiting for CRA's 2026 guide).
