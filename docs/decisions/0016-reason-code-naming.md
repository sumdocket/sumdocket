# 0016 — Reason-code and citation naming

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q19
- Kind: engine choice

## Decision

- **Reason codes:** `R<rule number, 2 digits>.<AREA>.<NAME>`, e.g. `R02.ACB.ACQUISITION_COST`,
  `R04.SL.DENIED`. The rule number is the rule's number in 05.
- **Error codes:** `E.<AREA>.<NAME>`, with `<AREA>` either a rule (`R01`, `R03`, `R04`) or
  an engine area (`SCOPE`, `PACK`, `JOURNAL`).
- **Citations:** each reason code carries one or more citations, each with an authority
  string (e.g. `ITA 53(1)(f)`, `CRA IT-456R para 12 (archived)`), a URL from 05, and a kind
  (`statute`, `administrative`, `guide`). Codes that depend on a decision record also
  carry the path to that file.
- The reason-code registry is closed: looking up an unregistered code is an error.

The initial registry is the table in the plan, T3.

## Authority

04 §2 ("Every output carries its legal citation"), 04 §8.
