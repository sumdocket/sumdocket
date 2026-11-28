# 0026 — A split of a security nobody holds is refused

- Status: accepted (review of PR #2, 2026-11-28)
- Plan question: none (raised in review)
- Kind: engine choice (refusal)

## Decision

A `split` (including a consolidation, which is the same event with the new count smaller
than the old) on a date when no taxpayer holds units of the security, in any
classification, is refused with `E.R08.NO_HOLDING`. Before this, it changed nothing and
left no trace. That made a split with a wrong date or a wrong security ID invisible, which
is the kind of journal mistake refusals exist to catch. It is now consistent with a
return of capital on an empty holding (decision 0020, point 3).

Units held only as business property count as held, because the split changes them.

A split for a security held **only in a registered account** is also refused. Registered
holdings are not in the journal (registered accounts are refused by name, and registered
repurchases enter only as declarations under decision 0009), so the engine sees no units.
That is correct under the journal model, but it means such a split must not be entered.

## Authority

CRA IT-65 (archived; administrative); 05 rule 8.
