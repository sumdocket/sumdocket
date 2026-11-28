# 0025 — A corporate action is one event carrying all of its facts

- Status: accepted (PR #2, 2026-11-28)
- Plan question: Q12
- Kind: engine choice (input shape; refusal)

## Decision

Each rollover (ITA 51, 85.1, 86, 87, 85) or spin-off (86.1) is entered as **one event**.
It carries every fact its route needs: the route, chosen from the transaction documents
and never from broker or press labels; the consideration; relative FMVs; and election
flags. A missing fact is refused. The engine never invents a zero basis or an even split
when FMVs are missing (05 Part 7 E).

## Authority

05 rules 9 and 10, Part 7 E.
