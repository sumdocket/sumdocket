# Event file format

Sumdocket's input journal, and every golden fixture, is a plain-text **JSON Lines**
file (decision 0017): one JSON object per line, one event per object, in journal
order. Line *n* is journal sequence number *n*.

The parser is strict. Anything it does not understand is an error naming the line,
never a guess.

## General rules

- UTF-8, one object per line, `\n` line endings. A missing final newline is accepted;
  blank lines are not.
- Every object has a `"kind"` key naming the event type.
- **Unknown keys, duplicate keys, `null` values and trailing data after the object are
  errors.**
- All required keys must be present. Optional keys are omitted, not sent empty; an empty
  string is an error.
- Event kinds the engine does not support (options, gifts and so on) are refused with
  `E.SCOPE.UNSUPPORTED_EVENT`, naming the kind.

## Value types

| Type | JSON form | Rules |
|---|---|---|
| ID | string | 1–64 chars, `[A-Za-z0-9][A-Za-z0-9_.-]*` |
| date | string | `YYYY-MM-DD`, a real calendar date |
| amount | **string** | non-negative plain decimal, **at most 8 decimal places** (decision 0015); no sign, exponent, separators or leading zeros. In the event's `currency`. |
| signed amount | **string** | an amount that may start with `-`; used only for `per_unit` |
| quantity | **string** | same rules as amount; fractional units allowed |
| seq | number | positive integer: the journal line number being referred to |
| year | number | positive integer, e.g. `2023` |
| currency | string | three uppercase letters, e.g. `CAD`, `USD`, `EUR` (the codes in the Bank of Canada's `FX<CCC>CAD` series) |
| boolean | `true` / `false` | a JSON literal, not a string; used for `specified_foreign_property` and `whole_history` |
| object | `{...}` | a nested object with exactly the keys listed for it, under the same rules as a line; used only for `receive` |
| list | `[{...}, ...]` | a non-empty array of such objects, in order; used only for `receive` |

Amounts and quantities are strings so they are never read as binary floating point.
Input with more than 8 decimal places is **rejected, not rounded**. The engine computes
with exact rationals and rounds only for display (cents, half away from zero; decision
0015).

## Event kinds

Keys are listed in canonical order; *optional* keys may be omitted.

| kind | keys |
|---|---|
| `define_taxpayer` | `id`; *`spouse_of`* (ID of an earlier taxpayer; decision 0002) |
| `define_account` | `id`, `taxpayer`, `type` (`taxable` only; `tfsa`/`rrsp`/`rrif` are refused in v0.1-core), *`location`* (`canada` or `foreign`; decision 0030) |
| `define_security` | `id`, `issuer`, `class`, *`ticker`*, `currency`, *`specified_foreign_property`* (boolean; decision 0030) |
| `attest_account_location` | `account`, `definition` (the exact active `define_account` seq), `location` (`canada` or `foreign`), `whole_history` (must be `true`) |
| `attest_security_sfp` | `security`, `definition` (the exact active `define_security` seq), `specified_foreign_property` (explicit boolean), `whole_history` (must be `true`) |
| `ticker_change` | `security`, `date`, `new_ticker` |
| `classify` | `security`, `classification` (`capital` or `business`) |
| `buy` | `account`, `security`, `trade_date`, `settlement_date`, `quantity`, `cost`, `commission`, `currency`, *`classification`* |
| `sell` | `account`, `security`, `trade_date`, `settlement_date`, `quantity`, `proceeds`, `commission`, `currency`, *`classification`* |
| `registered_repurchase_declaration` | `sale` (seq of the loss sale, or of a `taxable`, `85.1` or `85.1(5)` reorganization with a loss; decision 0047), `quantity` (`"0"` means no registered repurchase) |
| `reversal` | `target` (seq of the event being voided) |
| `return_of_capital` | `security`, `record_date`, `per_unit` (signed amount; negative for a negative T3 box 42), `currency`, *`payment_date`* |
| `reinvested_distribution` | `account`, `security`, `record_date`, `units`, `amount`, `currency`, *`payment_date`* |
| `split` | `security`, `date`, `new`, `old` (every `old` units become `new`; a consolidation has `new` < `old`) |
| `fractional_cash` | `account`, `security`, `date`, `proceeds`, `currency` |
| `opening_pool` | `taxpayer`, *`account`* (where the units are held; decision 0038), `security`, `date`, `units`, `acb`, `attestation` (where the ACB comes from) |
| `opening_loss_balance` | `taxpayer`, `year` (year of the loss), `amount` |
| `fx_conversion` | `account`, `date`, `from_currency`, `from_amount`, `to_currency`, `to_amount` |
| `foreign_cash_receipt` | `account`, `date`, `currency` (not `CAD`), `amount`, *`note`* |
| `foreign_cash_payment` | `account`, `date`, `currency` (not `CAD`), `amount`, *`note`* |
| `foreign_cash_transfer` | `from_account`, `to_account`, `date`, `currency` (not `CAD`), `amount` |
| `opening_foreign_cash` | `account`, `date`, `currency` (not `CAD`), `amount`, `acb` (CAD cost), `attestation` |
| `reorganization` | `route` (`51`, `85.1`, `85.1(5)`, `86`, `87` or `taxable`), `security` (given up), `date` (effective), `currency`, `receive` (list of *received*), *`boot_per_old`* (non-share consideration per old unit, at FMV; routes `86` and `taxable` only), `attest` |
| `elected_transfer` | `account`, `security`, `date`, `units`, `currency` (`CAD` only; decision 0048), `fmv` (the units' total FMV at the transfer), `elected_amount`, `receive` (list of `{security, units, fmv, type}`: total FMV immediately after; `type` is `preferred` or `common`), *`boot`* (total, at FMV), `attest` |
| `spin_off` | `security` (the original shares), `date`, `currency`, `receive` (one *received* object; `fmv_per_unit` required), `original_fmv_per_unit`, `attest` |
| `spin_off_election` | `taxpayer`, `spin_off` (seq of the spin-off), `year` (the return the 86.1 election is filed with), `attest` (where the election was made) |
| `rollover_election_out` | `taxpayer`, `reorganization` (seq of an `85.1` or `85.1(5)` reorganization the taxpayer reports at FMV), `attest` (where the gain was reported) |
| `t3_slip` | `taxpayer`, `year`, `issuer`, *`security`* (only when the slip covers exactly one), *`box_42`*, *`box_21`* (signed amounts; at least one is required). Recorded, never applied to ACB (decision 0045) |

A *received* object is `{security, units_per_old, fmv_per_unit?, allocation_percent?}`:
the new security, its units per old unit, and either its FMV per unit immediately after
or the issuer's allocation percentage, never both (decision 0046).

Notes:

- `cost` and `proceeds` are **totals**, not per-unit prices, and exclude commission.
- A return of capital is **per unit**: the engine multiplies it by the units each
  taxpayer holds on the record date, and refuses one with no units held (decision 0020).
  The record date drives the calculation. For a CAD distribution `payment_date` is
  optional and not used. A distribution in any other currency **must** have a
  `payment_date`: its exchange rate is taken on that date (decision 0033).
- Every amount in an event is in that event's one `currency`, commission included, so a
  CAD commission on a USD trade cannot be written; it is refused until an importer shows
  the case (decision 0034).
- Events on the same date run in journal order (decision 0007), except that
  `fx_conversion` from CAD, `foreign_cash_receipt` and `opening_foreign_cash` run before
  the date's other events (decision 0050), so a conversion entered after the purchase it
  paid for still counts first.
- Foreign currency is property with its own cost (05 rule 11). `fx_conversion`,
  `foreign_cash_receipt`, `foreign_cash_payment` and `opening_foreign_cash` acquire or
  dispose of it. `foreign_cash_transfer` moves it between one taxpayer's own accounts
  and is **not** a disposition (decision 0034). On a conversion to or from CAD, the CAD
  side is the actual cost or proceeds (decision 0027).
- `location` and `specified_foreign_property` are attestations for the T1135 flag; an
  omitted one means "not stated", never "no" (decision 0030).
- Historical attestations fill only a fact omitted from an earlier active definition.
  The ID and definition sequence must both match, and only one attestation of that
  fact can be active. Use one only if the fact applied throughout the history in the
  journal; this is not a change of location or property status at a particular date.
  It does not assign an opening position with no account. Recompute affected years
  after appending. Previously exported files are not changed.
- To undo a historical attestation, append a `reversal` targeting the attestation,
  not the original definition. Both lines remain in the journal. Readers before
  v0.5.0 cannot load a journal containing either attestation kind, including one
  later reversed. Update every reader before writing these events.
- A DRIP purchase is an ordinary `buy` with commission `"0"`. A reinvested distribution
  followed by a consolidation is a `reinvested_distribution` and then a `split`
  (decision 0020).
- `fractional_cash` has no units: it disposes of exactly the non-whole part of the
  account owner's holding (decision 0021).
  `commission` is required; write `"0"` when there was none (decision 0011).
- `trade_date` drives the calculation; `settlement_date` is stored but not used in
  v0.1-core (decision 0007).
- Corporate actions (decisions 0046–0049): `reorganization` and `spin_off` are per unit
  and apply to everyone holding the security on `date`; `elected_transfer`,
  `spin_off_election` and `rollover_election_out` belong to one taxpayer. `attest` is
  required on all five and names the document establishing the event and its
  conditions; an election's attestation is added to the note of the rows it changes. FMV per
  unit is required for every received security when there are two or more, and on the
  `taxable` route; allocation percentages may replace FMVs (all of them, summing to
  exactly 100) except on the `taxable` route. Cash in lieu of a fraction is a separate
  `fractional_cash` event. A rollover that 05 calls `rollover_51` and so on is entered
  as a `reorganization` with that route.
- Definitions must appear before the events that refer to them (decision 0007).
- Corrections are made by appending a `reversal`, never by editing earlier lines
  (decision 0014).

## Source

Except for historical attestations, events may carry an optional `source` object saying where an importer read it
(decision 0040):

```json
"source": {"file": "Activities.xlsx", "sha256": "<64 lowercase hex digits>", "row": 17}
```

- `file`: the import file's base name, no directory.
- `sha256`: the SHA-256 of that file's bytes.
- `row`: the 1-based row; the header is row 1.

Exactly these three keys. The source is part of the event, so it is stored in the
journal and enters the hash chain, but no calculation reads it. Hand-written events
omit it.

## Canonical form

Sumdocket writes events in a canonical, byte-stable form: `kind` first, then keys in
the order above, `source` last (its keys in the order shown), optional keys omitted when empty, amounts and quantities in their
shortest exact decimal form (`"1000.00"` becomes `"1000"`), compact JSON with no HTML
escaping. Reading a canonical file and writing it back gives identical bytes, and the
journal hash chain is computed over this form.

## Example

```jsonl
{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"Example Corp","class":"common","ticker":"EXA","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
{"kind":"buy","account":"A1","security":"S1","trade_date":"2025-02-03","settlement_date":"2025-02-04","quantity":"100","cost":"1000","commission":"10","currency":"CAD"}
{"kind":"sell","account":"A1","security":"S1","trade_date":"2025-08-05","settlement_date":"2025-08-06","quantity":"100","proceeds":"1300","commission":"15","currency":"CAD"}
```

A corporate action (decision 0047): every unit of S1 becomes one S2, half an S3 and $2 of boot.

```jsonl
{"kind":"reorganization","route":"86","security":"S1","date":"2025-06-02","currency":"CAD","receive":[{"security":"S2","units_per_old":"1","fmv_per_unit":"40"},{"security":"S3","units_per_old":"0.5","fmv_per_unit":"20"}],"boot_per_old":"2","attest":"Information circular of 2025-04-15, section 4.2"}
```
