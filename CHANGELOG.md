# Changelog

All notable changes to Sumdocket are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html). Before 1.0, a minor version
may change the event-file format; such changes are always listed under **Breaking**,
because a journal written for an older format stops loading until it is updated.

Adding a version heading here and merging it to master is how a release is made: the
release workflow tags, builds and publishes it. Details and verification:
[docs/releasing.md](docs/releasing.md).

## [Unreleased]

## [0.6.0] - 2026-12-20

### Added

- The column-mapped CSV importer reads semicolon- and tab-separated files,
  files with title lines above the header, grouped or decimal-comma numbers
  such as `1 234,56`, and amounts carrying a currency symbol. Each is declared
  in the schema (`delimiter`, `header-row`, `number-format`, `currency-symbol`)
  and never guessed; schemas without these lines read files as before
  (decision 0051).
- A column-mapped CSV can name a net amount column. A row is flagged unless
  the net equals the total plus the commission on a buy, or less it on a
  sell, which catches a net total mapped as the amount. Date layouts may
  include a time of day, and column names may hold a colon (decision 0052).

## [0.5.0] - 2026-12-19

### Breaking

- New explicit, reversible T1135 journal attestations can complete a missing
  original account location or specified foreign property declaration for its
  whole recorded history. Older versions cannot read journals containing these
  event kinds. Upgrade readers before writing either event; after a write,
  rolling back to an older parser is unsafe. Existing journals need no migration.

### Added

- Go callers can use structured T1135 refusal targets without parsing wording.
  Previously emitted CLI JSON stays unchanged.

## [0.4.0] - 2026-12-19

### Added

- `engine.Evaluate` lets callers list disposition years and obtain their summaries
  from one ledger calculation. `Compute` and `Summarize` remain available.

### Changed

- T1135 evaluation retains annual aggregates and the final position needed for
  carry-in instead of a full position snapshot after every event. This lowers memory
  use without changing tax rules, report values, refusals, or the journal format.
- T1135 now updates only changed positions for CAD buy/sell journals. Journals
  with FX, corporate actions, or proportional foreign-account costs continue to
  use the general calculation.
- The README now points to SumDocket, the hosted app at
  [sumdocket.com](https://sumdocket.com) that runs this engine: a link at the top, a
  section with a screenshot and what the app does, and a table for choosing between it
  and the command-line tool. The roadmap lists what each release contained.

## [0.3.0] - 2026-12-15

### Changed

- On one date, foreign cash that comes in (a conversion from CAD, a receipt, an
  opening balance) now counts before the day's other events, so a purchase paid
  for by a same-day conversion is no longer refused when the conversion was entered
  after it (decision 0050, amending 0007). Days with no foreign cash arriving are
  ordered exactly as before.

## [0.2.0] - 2026-12-13

### Added

- Historical replay for trades from 2020 through 2024, including purchases
  that contribute to later years' adjusted cost bases.
- A 2027 preview pack for testing the year boundary and January repurchases.
  It uses the existing shared parameters pending review. Annual summaries
  remain provisional after year end. Only 2025 has verified Schedule 3 lines.

## [0.1.0] - 2026-12-05

The first release. It has the same rules as v0.1.0-rc.2. By the owner's decision it is
released before a tax specialist has confirmed Rule 11a, the CAD amount of
broker-integrated currency conversions (decision 0043); if that confirmation changes
the rule, the fix follows as a patch release.

### Added

- **Event journal:** a strict JSON Lines event file
  ([format](docs/event-file-format.md)), stored in a local SQLite journal with a SHA-256
  hash chain; corrections are reversal events, never edits.
- **Engine:** exact rational arithmetic; every ledger row carries reason codes that
  resolve to Income Tax Act sections, CRA guidance and the engine's decision records;
  missing or ambiguous facts stop the calculation with an error.
- **Rules:** classification as capital or business; ACB and gains with each commission
  counted once; identical-property pooling across taxable accounts per owner;
  superficial losses, including a spouse's purchases and repurchases in a registered
  plan, which the user declares (registered accounts themselves are not tracked); return
  of capital, reinvested distributions and DRIPs; splits, consolidations and cash in
  lieu; per-year inclusion rate; net-capital-loss balances, reported but not applied (you
  choose how to apply them on your return).
- **Rule packs** for tax years 2025 and 2026. For 2026 the year summary is available;
  only the Schedule 3 export is refused until CRA publishes the 2026 line mapping.
- **Refusals with stable error codes:** each refusal names an `E.*` code (for example
  `E.R04.DECLARATION_MISSING`, `E.R09.FMV_REQUIRED`) instead of producing a plausible
  wrong number.
- **Foreign currency:** each amount at the Bank of Canada rate for its own date, foreign
  cash as property with its own ACB, the $200 net exclusion, and broker-integrated
  conversions at the actual CAD amount (pending a tax specialist's confirmation,
  decision 0043).
- **Corporate actions:** conversions (ITA 51), share exchanges (85.1), reorganizations of
  capital (86), amalgamations (87), section 85 transfers, taxable exchanges, the 85.1
  election-out, and foreign spin-offs with or without the 86.1 election.
- **Reports:** per-security ledger, year summary, 2025 Schedule 3 lines, the T1135 flag
  (whether Form T1135 is required, and Part A or B, from cost amount at any time in the
  year), T3 slip checks, and dividends in kind from non-elected spin-offs.
- **Importers:** Questrade and Wealthsimple exports and any CSV through a schema, each
  proposing events with their source row for review before loading.
- **CLI:** `init`, `load`, `ledger`, `year`, `rates fetch`, `import` and `version`.
- **Golden fixtures:** public worked examples with exact expected output for every rule
  the engine implements.

### Known limitations

- **Registered accounts (TFSA, RRSP, RRIF) are out of scope for v0.1.** Defining one is
  refused with `E.SCOPE.UNSUPPORTED_EVENT`; only a declared registered-plan repurchase
  enters the superficial-loss test. Full registered tracking is planned for v0.3.
- Also recorded in the [decision records](docs/decisions/): gift portions on rollovers,
  86.1 eligibility (attested, not checked), loss-producing section 85 transfers
  (refused), substituted property in superficial-loss windows (refused), and the 2026
  Schedule 3 lines (waiting for CRA's 2026 guide).

## [0.1.0-rc.2] - 2026-11-29

Release candidate for v0.1.0, published to check the release workflow end to end: six
archives, `SHA256SUMS`, attestations, and the version embedded in each binary. It has
every rule planned for v0.1.0: ACB and capital gains with reason codes citing the Income
Tax Act, superficial losses, foreign currency at Bank of Canada rates, corporate actions,
the 2025 Schedule 3 lines, the T1135 flag, and the Questrade, Wealthsimple and CSV
importers. The full list and known limitations are in the
[changelog at this tag](https://github.com/sumdocket/sumdocket/blob/v0.1.0-rc.2/CHANGELOG.md#unreleased).
Not yet the stable release: the foreign-currency treatment of broker conversions awaits a
tax specialist's confirmation (decision 0043).

`v0.1.0-rc.1` was tagged by hand and its build stopped at the version check, so it has
no release.
