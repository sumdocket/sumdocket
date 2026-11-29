# 0048 — Route 85: the elected amount, cost allocation, losses refused

- Status: accepted. The plan was approved with amendments in the PR #9 review of
  2026-11-29; the implementation was approved with notes in the review of the same day.
- Plan questions: slice C Q1, Q11; review notes 1 and 2
- Kind: statute (the formulas); engine choice (the loss refusal)

## Decision

An `elected_transfer` event is one taxpayer's 85(1) disposition of units of a security,
from one account, with: the property's FMV and the boot's FMV at the time of the
disposition; the elected amount; each received class with units, FMV immediately after,
and type (`preferred` or `common`); and `attest` naming the filed election (05: "Do not
assume the issuer filed the shareholder's election").

1. **Elected amount**, for capital property, in the statute's order (85(1)(b), (c), (c.1),
   (e.3); verbatim on PR #9):
   - (c) above the property's FMV: the FMV;
   - (c.1) below the lesser of FMV and cost amount (the units' ACB): that lesser amount;
   - (b) below the boot's FMV: the boot's FMV, "subject to paragraph (c)", so never above
     the property's FMV;
   - (e.3) where (c.1) and (b) both apply: the greater.

   Together: proceeds = max(min(elected, FMV), min(FMV, ACB), min(boot, FMV)). Every
   adjustment is shown on the row (`R09.ELECTED.AMOUNT_ADJUSTED`).
2. **Costs** (85(1)(f)–(h)):
   - boot: the lesser of its FMV and the property's FMV pro rata (f);
   - each preferred class: the lesser of its FMV and its FMV share of (proceeds − boot FMV)
     (g);
   - each common class: its FMV share of (proceeds − boot FMV − preferred cost), not below
     zero (h).
3. **A loss is refused (Q11, amended).** With FMV below ACB, (c.1) pins the elected amount
   at FMV and the transfer realizes a loss. The engine cannot see the transferee
   corporation to run the 40(2)(g) affiliated-person analysis that usually denies it, so
   a loss-producing 85 election is refused with `E.R09.LOSS_ELECTION`. Known limitation,
   to revisit.
4. The benefit rule 85(1)(e.2) is not modelled (0047 point 3).
5. **CAD only.** The elected amount is agreed in Canadian dollars, so the event's amounts
   are in CAD; a transfer of a foreign security is entered with its FMV and boot already
   in CAD. The engine refuses another currency rather than choose a rate for an elected
   amount. Boot is not tracked further: in CAD it is not property with its own ACB.
6. The cost amount in (c.1) is the ACB of the units transferred, their average share of
   the pool (05 rule 3). The row's note records the attestation and every limit that
   changed the elected amount.

## Authority

ITA 85(1)(a)–(c.1), (e.3), (f)–(h), 85(1.1)(a), 85(6), 40(2)(g); 05 rule 9E; decisions
0025, 0046, 0047.
