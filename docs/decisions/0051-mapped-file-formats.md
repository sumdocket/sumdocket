# 0051 — Mapped CSV file formats

- Status: accepted (owner, 2026-12-20)
- Plan questions: sumdocket-app column mapper
- Kind: engine choice (format)
- Extends: [0044](0044-generic-column-mapper.md)

## Decision

1. **Four optional schema lines** describe how a file is written. Each is declared by the
   person, never guessed, and a schema that sets none reads a file exactly as 0044 did:
   - `delimiter:` `comma` (default), `semicolon` or `tab`.
   - `header-row:` the line holding the column names (default 1). Lines above it are
     skipped as lines, not parsed as CSV, so a title with a stray quote cannot break the
     file. Rows keep their own line numbers in the file for `source` provenance (0040).
   - `number-format:` one of `1234.56` (default), `1,234.56`, `1 234,56`, `1.234,56`,
     `1234,56`. It applies to quantity, amount and commission. Grouping, when present,
     must be in threes; in `1 234,56` the group mark may be a space, a no-break space or
     a narrow no-break space. Ungrouped digits are accepted in every format.
   - `currency-symbol:` a symbol allowed once before or after an amount or commission,
     with at most one space between. It may not hold digits, signs, spaces, dots or
     commas. The symbol is not checked against the currency column: the currency column
     alone names the currency.
2. **A value that does not fit the declared format flags its row** with the column, the
   value and the format, and nothing is proposed for it (0040). The 8-decimal limit
   (0015) still applies after the number is read.
3. **No new tax behaviour.** These lines change only how text becomes a decimal; the
   rules that use the decimals are unchanged.

## Authority

Decisions 0015, 0040, 0044.
