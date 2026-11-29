# 0047 — Rollover routes 51, 85.1, 86, 87; taxable exchanges; the 85.1 election-out

- Status: accepted (PR #9 review, 2026-11-29)
- Plan questions: slice C Q5, Q6, Q7, Q11
- Kind: statute (the formulas); engine choice (scope and refusals)

## Decision

For each pool holding the old security, with units U and ACB A:

| Route | Old pool | New shares' cost | Gain |
|---|---|---|---|
| `51` | units out; **not a disposition** (51(1)(c)) | A × class FMV / all new FMV (51(1)(d)) | none |
| `85.1`, `85.1(5)` | deemed disposed of at A (85.1(1)(a)(i)) | A, by FMV if several classes | 0 |
| `86` | proceeds = new shares' cost + boot (86(1)(c)) | (A − boot), floored at 0, by FMV (86(1)(b)); boot costs its FMV (86(1)(a)) | max(boot − A, 0) |
| `87` | deemed disposed of at A (87(4)) | A, by FMV of the new classes | 0 |
| `taxable` | disposition at the FMV of everything received (05 rule 2; ITA 40(1)) | each class its FMV | FMV received − A |

1. **Deemed dispositions are reported**, including those with a nil gain (05 rule 20:
   "report actual and deemed dispositions, including ... transactions producing no
   tax"). Route 51 is not a disposition and is not reported.
2. **85.1 election-out (Q6):** a `rollover_election_out` event names the taxpayer and the
   `85.1` or `85.1(5)` reorganization. For that taxpayer 85.1 does not apply at all: a
   disposition at the FMV of the shares received, which then cost their FMV.
3. **Benefit to a related person (Q5)** (51(2), 86(2), 87(4)'s gift portion) is not
   modelled in v0.1; the `attest` confirms none.
4. **Losses (Q11).** Routes 51, 85.1, 86 and 87 produce no loss by construction. A
   `taxable` exchange or an election-out can: rule 4 then runs as for a sale, with the
   registered-repurchase declaration (0009) referencing the reorganization. Received
   shares are a different property, not identical or substituted property for the old
   ones; that is a known limitation where substituted-property facts would matter. Two
   members of one declared household both realizing a loss on the same exchange is
   refused (their windows would overlap, 0018).
5. **Refusals:** no taxpayer holds the old security on the date; a received security is
   not defined or not classified like the old one; boot on 51, 85.1 or 87; missing FMVs
   where 0046 point 3 requires them.

## Authority

ITA 40(1), 51(1), 85.1(1)–(2), (5)–(6), 86(1), 87(4); 05 rules 2, 4, 9, 20, Part 7 E;
decisions 0009, 0018, 0025, 0046.
