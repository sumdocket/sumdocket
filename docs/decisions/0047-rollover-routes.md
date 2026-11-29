# 0047 — Rollover routes 51, 85.1, 86, 87; taxable exchanges; the 85.1 election-out

- Status: accepted. The plan was approved with amendments in the PR #9 review of
  2026-11-29; the implementation was approved with notes in the review of the same day.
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
   disposition at the FMV of the shares received, which then cost their FMV. The
   reorganization must then give `fmv_per_unit` for every class (`E.R09.FMV_REQUIRED`);
   other holders still roll over.
3. **Benefit to a related person (Q5): known limitation.** The gift-portion rules in
   51(2), 86(2) and 87(4)(c)–(e) change the proceeds, deny the loss and reduce the cost
   where part of the value goes to a related person. They are not modelled in v0.1; the
   `attest` confirms none applies.
4. **Choosing the route.** The statute ranks the routes, and the user picks the one the
   documents establish: 51(1) does not apply to an exchange to which 85(1) or section 86
   applies (51(4)), and 86(1) does not apply where 85(1) applies (86(3)). So a
   conversion that is also a reorganization of capital is entered as route 86, and a
   transfer with a joint 85(1) election as an `elected_transfer`, never as 51 or 86.
5. **Losses and rule 4 (Q11).** Routes 51, 85.1, 86 and 87 produce no loss by construction. A
   `taxable` exchange or an election-out can: rule 4 then runs as for a sale, with the
   registered-repurchase declaration (0009) referencing the reorganization; that one
   declaration serves every taxpayer with a loss on it. A nonzero quantity means
   registered units were replaced by the exchange as well, which the substituted-property
   refusal below covers. Shares
   received are acquisitions of that security in its own windows (0046 point 9). Two
   members of one declared household both realizing a loss on the same exchange is
   refused (their windows would overlap, 0018).
   **Substituted property.** Rule 4's second test is ownership of the property *or the
   substituted property* at the window's end (05 rule 4), and 53(1)(f) adds the denied
   loss to it. The engine does not trace substituted property, so it refuses
   (`E.R04.SUBSTITUTED_PROPERTY`) a loss sale whose window contains both a reacquisition
   of the sold security and a corporate action replacing it before the window ends,
   rather than reporting the loss as allowed. Without a reacquisition nothing can be
   denied, and the exchange goes ahead.
6. **Refusals:** no taxpayer holds the old security on the date (`E.R09.NO_HOLDING`); a received security is
   not defined or not classified like the old one (`E.R09.CLASSIFICATION_MISMATCH`);
   boot on 51, 85.1 or 87; missing FMVs where 0046 point 3 requires them. A business
   security is converted outside the capital ledger and listed as excluded.

## Authority

ITA 40(1), 51(1), 85.1(1)–(2), (5)–(6), 86(1), 87(4); 05 rules 2, 4, 9, 20, Part 7 E;
decisions 0009, 0018, 0025, 0046.
