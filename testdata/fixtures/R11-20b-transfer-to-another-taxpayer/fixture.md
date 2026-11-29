as-of: 2025-12-31

# R11-20b: a foreign cash transfer to someone else's account is refused

Decision 0034.

- **synth**: US$600 "transferred" from T1's account A1 to T2's account B1.

A transfer moves cash between one taxpayer's own accounts. Giving cash to another person is
a disposition with its own consequences, so the journal refuses the event with
`E.EVENT.INVALID` rather than treat it as a move.
