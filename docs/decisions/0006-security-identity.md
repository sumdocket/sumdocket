# 0006 — Security identity and ticker changes

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q9
- Kind: engine choice (identity is a fact the user supplies)

## Decision

1. A security is a **user-declared ID** with declared material attributes: at minimum
   issuer and class/series. Tickers are display labels, not identity.
2. The pool key is (taxpayer, security ID). Two securities with different IDs never
   share a pool, even if their tickers match.
3. A **ticker-change event** is in scope for v0.1-core. It changes the display ticker of
   an existing security ID and leaves the pool untouched (fixture R3-06).
4. A change in material attributes is not a ticker change. It needs a corporate-action
   event (05 rule 9), which is out of scope, so it is rejected.

## Authority

ITA 47(1); CRA IT-387R2 (archived) — 05 rule 3 ("identity compares material attributes,
not merely ticker ... The engine must preserve identity through ticker changes");
05 Part 7 A.
