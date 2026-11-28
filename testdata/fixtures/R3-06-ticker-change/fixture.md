as-of: 2025-12-31

# R3-06: a ticker change does not change identity

Rule 3 (ITA 47(1); CRA IT-387R2, archived). Decision 0006.

- **05-mech**: "The engine must preserve identity through ticker changes."
- **synth**: buy 100 for $1,000 as EXA, ticker becomes EXB, then sell 100 for $1,300.

There is one pool throughout. The ticker change gets its own row with
`R03.IDENTITY.TICKER_CHANGE` and leaves units and ACB untouched. The sale draws on the
full $1,000 ACB for a **$300** gain. The pool shows the current ticker, EXB.
