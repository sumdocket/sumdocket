# 0050 — Same-day foreign cash: arrivals come first

- Status: accepted (Noufal, 2026-12-15, in the sumdocket-app review of issue #205). Amends
  decision 0007 point 3.
- Plan question: none (raised by the hosted app, sumdocket-app#205 and #207)
- Kind: **engine choice, not law**, like 0007

## Context

Decision 0007 orders events with the same trade date by journal sequence number. For
foreign cash that makes the date alone not enough: a US-dollar purchase funded by a
conversion on the same day is refused (`E.R11.INSUFFICIENT_CASH`) unless the conversion was
entered first. Wealthsimple converts at the moment of a US-dollar purchase and its export
holds no conversion row, so the person adds the conversion afterwards, and it lands after the
purchase. The only way through was to date the conversion a day early: a date the person
knows is wrong, entered to satisfy the engine. That costs more trust than an ordering
convention is worth.

## Decision

1. On one date, an event that **brings foreign cash in and spends none** runs before the
   other events of that date:
   - `fx_conversion` from CAD to another currency;
   - `foreign_cash_receipt`;
   - `opening_foreign_cash`.
2. Among those, and among all other events of the date, journal sequence still decides
   (0007 point 3). Nothing changes between dates.
3. Everything else keeps its place: buys, sells (including a sale whose proceeds are in a
   foreign currency), `fx_conversion` out of a foreign currency (it spends that currency),
   `foreign_cash_payment`, `foreign_cash_transfer`, returns of capital, distributions and
   every other event. So a journal with no foreign cash is ordered exactly as before.

## Consequences

- A purchase on the day its currency arrives is no longer refused for the order the two
  were entered in. The conversion is entered on its real date.
- Results change only for a day with both an arrival of foreign cash and an event that
  spends that currency, where the arrival was entered after the spend. Before this decision
  such a day was refused when the arrival was needed to cover the spend; when it was not
  needed, the spend now draws on the pool's average cost after the arrival, so the currency
  gain or loss on that spend moves accordingly (05 rule 11; 0034 averaging).
- The T1135 position is taken after every event (decision 0038), so on such a day the
  highest cost amount can now include the arrival before the spend.
- Fixtures: R11-23 (a same-day conversion entered after the purchase counts first),
  R11-24 (a same-day sale's foreign proceeds keep journal order), R3-07 (CAD same-day trades
  keep journal order). Every earlier fixture is unchanged.

## Caveat

As with 0007, this is a convention the engine needs to be deterministic, recorded so users
can see it and challenge it. Within a day the inspected sources do not settle order (05
Part 7 F); money that pays for a purchase is in hand before the purchase settles.

## Authority

05 Part 7 F; 05 rule 11; decisions 0007, 0034, 0038.
