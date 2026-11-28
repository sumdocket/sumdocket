# 0028 — Currency losses are not tested for superficial loss (known limitation)

- Status: accepted (PR #5 research pass, 2026-11-28)
- Plan question: slice D Q9
- Kind: engine choice (documented known limitation; the law is unsettled)

## Decision

A loss on disposing of foreign currency from the cash pool (05 rule 11) is reported
**without a rule 4 superficial-loss test**. Each currency loss row carries the reason
`R11.CASH.RULE4_NOT_APPLIED`, which names this decision as a known limitation.

Applied literally, rule 4 would deny almost every currency loss: anyone who still holds
USD at the end of the 61-day window has "acquired identical property". The engine does
not do that.

## Why it is a limitation, not settled law

- CRA technical interpretations **2008-0280111I7** (January 6, 2009) and
  **2017-0705201C6** (October 6, 2017) conclude that cash is not property for the
  stop-loss provisions in foreign-exchange-loss contexts. Both are reproduced at
  taxinterpretations.com.
- A **March 2010 CRA letter** applies superficial-loss denial to transfers of US dollars,
  without reconciling that with the interpretations above.

CRA's position is therefore not consistent. The engine follows the two technical
interpretations and says so on every affected row. A user whose facts match the 2010
letter should get advice.

## Authority

ITA 54 ("superficial loss"), 40(2)(g)(i), 39(2); 05 rules 4 and 11. CRA technical
interpretations 2008-0280111I7 and 2017-0705201C6 (administrative; via
taxinterpretations.com, as found in the PR #5 research pass).
