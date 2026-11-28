# 0014 — Corrections are reversal events

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q17
- Kind: engine choice

## Decision

The journal is append-only. A wrong event is corrected by appending a `Reversal` event
that names the sequence number of the event it voids, followed by a new correct event if
one is needed. Computation treats a reversed event as absent.

- Reversing a nonexistent event, an already-reversed event, or a `Reversal` event is an
  error (`E.JOURNAL.BAD_REFERENCE`).
- Amendment events ("replace event N with ...") are deferred past v0.1-core.

## Authority

04 §2 ("Corrections are new reversal/adjustment events, never edits").
