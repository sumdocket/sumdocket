# Where the importers' formats come from

Decision 0019: broker formats come from evidence, never guesses. The full record, with
what each source showed, is in docs/plan/slice-e-importers.md §1. In short:

## Questrade (decision 0041)

- **tsiemens/acb** (MIT; <https://github.com/tsiemens/acb>): column names, action codes,
  FXT pairing, REI symbol recovery. Facts only; no code or test files copied. Thanks to
  its author.
- **An export-derived sample** (wukenny/questrade_acb_calculator, no licence): used only
  as a private reference outside this repository; nothing from it is committed. It
  settled that cells are text and that `Transaction Date` is the trade date.
- **ombg/portfolio-tracker** and **steveseguin/finmgr** (GPL-3.0) parsers: facts only.
- **Questrade help pages**: the export is "Export to Excel".

## Wealthsimple (decision 0042)

- A user's real header, quoted on the Portfolio Performance forum (Feb 2026).
- **davidhayesbc/finance** anonymized fixtures (Apache-2.0): format reference.
- **ombg/portfolio-tracker** PR #51, checked against a real export: activity pairs and
  description shapes ("executed at", "received on"). Facts only.
- **mycostbase.ca** and **tickerscribe.com** vendor notes: header layouts, footer, side
  from `activity_sub_type`.

Every fixture in this tree is synthetic and written for this project. Mappings not yet
seen in a real export are marked "documented, not verified against a real export" in the
code and in the review report.
