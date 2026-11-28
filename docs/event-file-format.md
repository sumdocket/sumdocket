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
- Event kinds the engine does not support (rollovers, spin-offs, options, FX and so on)
  are refused with `E.SCOPE.UNSUPPORTED_EVENT`, naming the kind.

## Value types

| Type | JSON form | Rules |
|---|---|---|
| ID | string | 1–64 chars, `[A-Za-z0-9][A-Za-z0-9_.-]*` |
| date | string | `YYYY-MM-DD`, a real calendar date |
| amount | **string** | non-negative plain decimal, **at most 8 decimal places** (decision 0015); no sign, exponent, separators or leading zeros. CAD only. |
| signed amount | **string** | an amount that may start with `-`; used only for `per_unit` |
| quantity | **string** | same rules as amount; fractional units allowed |
| seq | number | positive integer: the journal line number being referred to |
| year | number | positive integer, e.g. `2023` |

Amounts and quantities are strings so they are never read as binary floating point.
Input with more than 8 decimal places is **rejected, not rounded**. The engine computes
with exact rationals and rounds only for display (cents, half away from zero; decision
0015).

## Event kinds

Keys are listed in canonical order; *optional* keys may be omitted.

| kind | keys |
|---|---|
| `define_taxpayer` | `id`; *`spouse_of`* (ID of an earlier taxpayer; decision 0002) |
| `define_account` | `id`, `taxpayer`, `type` (`taxable` only; `tfsa`/`rrsp`/`rrif` are refused in v0.1-core) |
| `define_security` | `id`, `issuer`, `class`, *`ticker`*, `currency` (`CAD`) |
| `ticker_change` | `security`, `date`, `new_ticker` |
| `classify` | `security`, `classification` (`capital` or `business`) |
| `buy` | `account`, `security`, `trade_date`, `settlement_date`, `quantity`, `cost`, `commission`, `currency`, *`classification`* |
| `sell` | `account`, `security`, `trade_date`, `settlement_date`, `quantity`, `proceeds`, `commission`, `currency`, *`classification`* |
| `registered_repurchase_declaration` | `sale` (seq of the loss sale), `quantity` (`"0"` means no registered repurchase) |
| `reversal` | `target` (seq of the event being voided) |
| `return_of_capital` | `security`, `record_date`, `per_unit` (signed amount; negative for a negative T3 box 42), `currency`, *`payment_date`* |
| `reinvested_distribution` | `account`, `security`, `record_date`, `units`, `amount`, `currency` |
| `split` | `security`, `date`, `new`, `old` (every `old` units become `new`; a consolidation has `new` < `old`) |
| `fractional_cash` | `account`, `security`, `date`, `proceeds`, `currency` |
| `opening_pool` | `taxpayer`, `security`, `date`, `units`, `acb`, `attestation` (where the ACB comes from) |
| `opening_loss_balance` | `taxpayer`, `year` (year of the loss), `amount` |

Notes:

- `cost` and `proceeds` are **totals**, not per-unit prices, and exclude commission.
- A return of capital is **per unit**: the engine multiplies it by the units each
  taxpayer holds on the record date, and refuses one with no units held (decision 0020).
  The record date drives the calculation; `payment_date` is stored but not used.
- A DRIP purchase is an ordinary `buy` with commission `"0"`. A reinvested distribution
  followed by a consolidation is a `reinvested_distribution` and then a `split`
  (decision 0020).
- `fractional_cash` has no units: it disposes of exactly the non-whole part of the
  account owner's holding (decision 0021).
  `commission` is required; write `"0"` when there was none (decision 0011).
- `trade_date` drives the calculation; `settlement_date` is stored but not used in
  v0.1-core (decision 0007).
- Definitions must appear before the events that refer to them (decision 0007).
- Corrections are made by appending a `reversal`, never by editing earlier lines
  (decision 0014).

## Canonical form

Sumdocket writes events in a canonical, byte-stable form: `kind` first, then keys in
the order above, optional keys omitted when empty, amounts and quantities in their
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
