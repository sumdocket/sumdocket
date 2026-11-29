# 0046 — Corporate actions: events, inputs and FMV timing

- Status: accepted. The plan was approved with amendments in the PR #9 review of
  2026-11-29; the implementation was approved with notes in the review of the same day.
- Plan questions: slice C Q2, Q3, Q4, Q9, Q10, Q12 (docs/plan/slice-c-rollovers.md)
- Kind: engine choice (input shape), refining 0025

## Decision

1. **Security-wide events, entered per unit** (as `split` and `return_of_capital`,
   0020), apply to every taxpayer holding the old security on the effective date:
   - `reorganization`: routes `51`, `85.1`, `85.1(5)`, `86`, `87` and `taxable` (0047);
   - `spin_off`: route 86.1 (0049).
   **Per-taxpayer events** carry what belongs to one taxpayer: `elected_transfer`
   (route 85, 0048), `spin_off_election` (0049) and `rollover_election_out` (0047).
2. **`attest` is required** on every corporate-action event, the two elections included:
   free text naming the document that establishes the route and its conditions (arm's
   length, control, residence, "no benefit to a related person"), or for an election,
   where it was made or the gain reported. The engine cannot check those facts, so the
   user records where they read them (05 Part 7 A, E). An election's attestation is
   added to the note of the rows it changes. (The elections gained the field in the
   follow-up to the PR #9 review.)
3. **Received securities** are listed with units per old unit and, where the route
   needs it, FMV per unit. FMV is required for every received class when there are two or
   more classes (51(1)(d), 86(1)(b), 87(4)), for the `taxable` route and the 85.1
   election-out (cost = FMV), and for spin-offs (86.1(3)). With one class and no boot,
   all ACB goes to that class and FMV is optional.
4. **Issuer allocation percentages** may replace FMVs for the ACB allocation (Q3): issuers
   publish them from their own FMVs. They must be given for every received class, sum to
   exactly 100, and the `attest` names the issuer's notice. They are not accepted where
   an absolute FMV is the cost (taxable route, election-out, non-elected spin-off).
5. **FMV timing** is each section's: received shares "immediately after" the exchange
   (51(1)(d), 86(1)(b), 87(4)); spin-off and original shares "immediately after the
   distribution" (86.1(3)); for route 85, the transferred property and the boot "at the
   time of the disposition", preferred and common shares "immediately after" (85(1)(c),
   (f)–(h)).
6. **Boot** (non-share consideration, at FMV) is allowed only on routes `86`, `taxable`
   and `85`. 51(1), 85.1(2)(d) and 87(4) require shares-only consideration (Q4). Cash in
   lieu of a fraction stays a separate `fractional_cash` event (0021).
7. **Fractions** stay exact (0015); new units may be fractional (Q10).
8. **Classification.** The old and every received security must be classified, alike.
   Business-classified holdings are listed as excluded, as for return of capital (0005).
9. **Units by account** move in proportion, for T1135 (0038). Received shares are
   acquisitions for rule 4's window, read literally: the taxpayer acquires them.
10. **Domestic spin-offs** are entered as the route(s) the issuer's tax notice names, using
    `reorganization` with the issuer's allocation percentages (Q9). `spin_off` is only
    for 86.1.
11. **Scope (recorded):** route 51 is shares-only in v0.1; debt under 51 and bonds on
    amalgamation (87(6)) are future scope (Q12). 53(2)(g.1) adjustments
    (51(1)(d.1)–(d.2), 86(4)) are out of scope: they arise in flow-through contexts.

## Authority

ITA 51(1), 85, 85.1, 86(1), 87(4), 86.1(3); 05 rules 9, 10, Part 7 A, E; decisions 0005,
0015, 0020, 0021, 0025, 0038.
