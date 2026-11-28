# 0038 — T1135: when the flag appears, where holdings are, and missing locations

- Status: accepted (PR #5, 2026-11-29); points 1 and 3 confirmed by the owner the same day,
  point 3 with the overdraw rule below
- Plan questions: slice D §3; follows decisions 0030, 0034, 0035
- Kind: engine choice (scope and refusals); 05 rule 13 gives the trigger, not these mechanics

## Decision

1. **When the flag appears.** A year summary has a T1135 block only when something it
   depends on is held at some time in the year: a security attested as specified
   foreign property, a security whose currency is not CAD, foreign cash, or anything in
   an account marked `foreign`. Otherwise there is no block, and the summary makes no
   claim about T1135 either way. A CAD-only journal is unchanged and is not refused for
   missing attestations.
2. **What must be stated when it appears.** Every security held in the year needs
   `specified_foreign_property` (else `E.R13.SFP_UNDECLARED`). Every holding whose
   location changes the cost amount needs a located account: units of a security that is
   not foreign property in itself, and foreign cash (else `E.R13.LOCATION_UNDECLARED`). A
   security attested as foreign property counts wherever it is held, so its account's
   location is not needed. `opening_pool` gains an optional `account` so that opening
   positions can be located. Refusals replace only the T1135 block
   (`t1135_refused`); the rest of the summary stands.
3. **Holdings by account.** Units and foreign cash are tracked per account in event
   order. The cash a foreign return of capital pays goes to each account by the units it
   held on the record date. A transfer between the taxpayer's own accounts moves cash
   from one location to the other with no disposition (decision 0034).

   **Overdraws are refused, never reallocated.** A sale or payment larger than what its
   named account holds is allowed in the ledger, because the pool holds enough. But the
   engine cannot tell which other account the rest came from, and choosing an order would
   be invented behaviour. The account is floored at zero, the other accounts keep their
   holdings, and the event is recorded as an overdraw. The per-account sums are then
   wrong from that event on, for every later year too. So a T1135 block for any year at
   or after an overdraw is refused with `E.R13.ACCOUNT_OVERDRAWN`, naming the event and
   the account, when the overdrawn holding's location matters: foreign cash, or a
   security not attested as foreign property. A security attested as foreign property
   counts wherever it is held, so its overdraws are exempt. The fix for cash is the
   `foreign_cash_transfer` that moved it. Securities have no in-kind transfer event yet,
   which the refusal says.

   A foreign return of capital always has a record date: `record_date` is required on
   every `return_of_capital`, and the event file refuses a missing one (`E.EVENT.INVALID`)
   before the engine sees it, as it does a missing `payment_date` on a foreign one
   (decision 0033).
4. **Cost amount at any time.** After every event, the cost amount is the full ACB of each
   security attested as foreign property, plus, for other securities and for foreign
   cash, the pool's ACB times the share held in `foreign` accounts. The year's figure is
   the largest amount in effect in the year, counting what was carried in on January 1,
   with the date it was first reached. Required above $100,000; Part B required at
   $250,000 or more (decision 0030). Both thresholds are rule pack parameters.

## Authority

ITA 233.3(1), (3); 05 rule 13; CRA "Questions and answers about Form T1135" (read
2026-11-28); decisions 0030, 0034, 0035.
