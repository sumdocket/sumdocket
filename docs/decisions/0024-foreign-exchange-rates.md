# 0024 — Foreign exchange rates come from an imported file; the engine stays offline

- Status: accepted (PR #2, 2026-11-28); "4-decimal" in point 2 superseded by
  [0031](0031-rates-file-inputs.md) point 2 (rates are used exactly as published); point 1
  amended by [0039](0039-rates-fetch-command.md) (an explicit `rates fetch` command)
- Plan questions: Q2, Q13
- Kind: engine choice

## Decision

1. **The engine never uses the network.** That is a trust feature. Bank of Canada rates
   are imported from a rates file the user downloads, passed to the CLI alongside the
   events. Live fetching may come with the hosted layer, outside the engine.
2. Each foreign-currency leg is translated **exactly at the published 4-decimal Bank of
   Canada rate** for its own date, or the closest preceding quoted day (05 rule 11).
   Rounding happens only for display (decision 0015).
3. Every translation stores the rate's **source, date and direction** (05 Part 7 D).

## Authority

ITA 261(1)/(2); CRA Folio S5-F4-C1; 05 rule 11, Part 7 D.
