# 0023 — Schedule 3 line mapping is versioned per year; unverified years are refused

- Status: accepted (PR #2, 2026-11-28)
- Plan question: Q11
- Kind: engine choice (refusal)

## Decision

Each rule pack carries its own Schedule 3 line mapping, verified against that year's CRA
guide. 05 confirms the 2025 guide's lines 13199 and 13200 for share and fund
dispositions. 2026 has no verified mapping yet, so a 2026 Schedule 3 export is refused
with an explicit error until the mapping is verified against the 2026 guide and added to
the 2026 pack. The year summary itself is still available for 2026.

## Mapping for 2025 (verified)

From CRA guide T4037, *Capital Gains – 2025*, "Publicly traded shares, mutual fund units,
deferral of eligible small business corporation shares and other shares (line 4)":
**line 13199** is total proceeds of disposition and **line 13200** is total gain or loss.

A return of capital in excess of ACB (rule 6) is a deemed capital gain with no sale. Per
CRA RC4169, *Tax Treatment of Mutual Funds for Individuals*, it goes on line 13200, with
zero on line 13199. The summary therefore lists it with zero proceeds.

## Authority

05 rule 20 ("Version Schedule 3 line mappings independently per year"); 04 §6.
