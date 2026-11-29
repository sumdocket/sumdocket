# 0049 — Spin-offs: 86.1 with the taxpayer's election; 52(2) without it

- Status: accepted. The plan was approved with amendments in the PR #9 review of
  2026-11-29; the implementation was approved with notes in the review of the same day.
- Plan questions: slice C Q8, Q9
- Kind: statute

## Decision

1. **With the taxpayer's election** (`spin_off_election`, naming the `spin_off` and the
   year it was filed with the return; 86.1(2)(f)): not income (86.1(1)). For each pool of
   the original shares, with cost A, the reduction is A × B / C, B = the spin-off shares'
   FMV and C = original plus spin-off FMV, both immediately after the distribution; the
   spin-off shares cost the reduction (86.1(3)). FMVs are ratios here, so their currency
   needs no translation.
2. **Without the election, or if the distribution is not eligible:** 86.1(1)(b) keeps
   eligible distributions out of 52(2), so otherwise 52(2) applies. The spin-off shares
   cost their FMV (translated at the distribution date if foreign, 0033); the original
   ACB is unchanged; the year summary lists a **dividend in kind** of that FMV, which is
   income outside the capital ledger for the user to report.
3. **Scope note:** this is the only part of ITA section 52 implemented. 52(3) stock
   dividends and the corporate-class reinvested distributions that 0020 point 7 left out
   remain out of scope.
4. **Election timing.** The election is filed with the return, so it is often entered
   after the distribution. Until it is, results use point 2; entering it changes them.
5. Domestic spin-offs are not 86.1 (0046 point 10).
6. **Eligibility is attested, not checked: known limitation.** 86.1 covers foreign
   spin-offs only. Whether a distribution is eligible under 86.1(2)(a)–(e) (the distribution covers
   all the taxpayer's common shares and consists solely of common shares the distributing
   corporation owned; both corporations are US-resident, widely held and listed, and the
   distribution is tax-free to US shareholders, or for a prescribed distribution the same
   in a treaty country; and the corporation gives the Minister the required information
   within six months) depends on facts about the corporations that the
   engine cannot see. The `spin_off` event's `attest` names the issuer documents that
   establish them; with the taxpayer's election the engine applies 86.1 on that basis.

## Authority

ITA 52(2), 86.1(1)–(3); 05 rule 10; decisions 0020, 0033, 0046.
