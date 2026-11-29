# 0045 — Slip entry: recorded facts, a box 42 check, T3 box 21 reported separately

- Status: accepted (PR #7 owner answers, 2026-11-29)
- Plan questions: slice E Q8, Q9, Q10
- Kind: engine choice (05 rule 6 and Part 7 C applied)

## Decision

1. **A `t3_slip` event records what a T3 says**: taxpayer, tax year, issuer, the security
   it covers if it covers exactly one, box 42 and box 21. It has **no ACB effect**.
   05 rule 6: "A consolidated broker T3 total cannot establish allocation among
   securities"; 05 Part 7 C: "flag unallocatable amounts for human confirmation rather
   than guessing". 0020 point 2 already refuses total-only ROC.
2. **Box 42 check.** At year end, for a T3 naming one security, box 42 is compared with
   the year's `return_of_capital` effects on that taxpayer's pool of that security (per
   unit × units held on each record date). A difference is a flag in the year summary,
   never an adjustment. A T3 with box 42 and no single security is flagged as
   unallocatable.
3. **T5 slips move to v0.2 (Q9).** Nothing on a T5 changes ACB.
4. **T3 box 21 (Q10)** is shown in the year summary apart from dispositions, mapped to
   Schedule 3 line 17600 in the 2025 rule pack; 2026 has no mapping and its export is
   refused, as with 0023. It is never added to ACB (05 Part 7 C; 05 rule 20: "A T3
   allocation is separate from gain on selling units").

## Authority

05 rules 6, 20, Part 7 C; T4037 (2025): slip amounts are reported "on lines 17400 and
17600"; Schedule 3 line text: 17600, capital gains (or losses) from T3 information slips;
decisions 0020, 0023.
