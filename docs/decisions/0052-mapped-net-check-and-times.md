# 0052 — Mapped CSV net amount check and times in dates

- Status: accepted (owner, 2026-12-20)
- Plan questions: sumdocket-app column mapper
- Kind: engine choice (format)
- Extends: [0044](0044-generic-column-mapper.md), [0051](0051-mapped-file-formats.md)

## Decision

1. **Net amount check.** An optional `net-amount-column` names the broker's net total.
   The row is flagged unless the net equals the amount plus the commission on a buy, or
   the amount less the commission on a sell, exactly, as the Questrade importer checks
   gross, commission and net (0041 point 4). It catches a net column mapped as the
   amount, which would count the commission twice. Nothing is computed as quantity ×
   price, and no tolerance is applied. The net amount is read in the schema's number
   format and may carry its currency symbol (0051).
2. **Colons in schema values.** A schema key ends at its line's first colon, so a date
   layout with a time of day (`date-format: 2006-01-02 15:04:05`) or a column name with a
   colon can be written. An `action` line still ends at its last colon, so an action
   value may hold one. Schemas that parsed before parse the same way.
3. **Times of day** in a date layout are read and dropped: the trade date is the date as
   the file writes it, with no time zone conversion.

## Authority

Decisions 0040, 0041, 0044, 0051.
