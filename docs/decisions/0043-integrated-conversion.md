# 0043 — Foreign security traded in CAD: the actual CAD amount (integrated conversion)

- Status: accepted (PR #7 owner answers, 2026-11-29). **The spread-allocation policy is
  pending confirmation by a Canadian tax specialist**; the engine says so on every row
  that relies on it.
- Plan questions: slice E Q5, Q5a
- Kind: engine choice (author guidance; official sources consistent but silent)

## Decision

1. **Case A, integrated conversion.** When a broker converts CAD to a foreign currency as
   part of buying a security priced in that currency (or the account is a CAD account),
   the security's ACB is the **actual CAD paid**, including the broker's FX spread and
   fees, counted once. No Bank of Canada translation is applied and no foreign cash pool
   moves. The same holds for a sale converted back to CAD as part of the trade: proceeds
   are the actual CAD received, so the spread reduces them once (Q5a).
2. **Case B, foreign cash already held.** Two legs, as built in slice D: the security's
   cost or proceeds is translated at the trade-date rate (0024, 0033), and the foreign
   cash spent or received is a disposal or acquisition in its own pool with its own CAD
   ACB (0034). Earlier conversion costs therefore land in the currency gain or loss
   (subject to the $200 net exclusion, 0029), never in the shares.
3. **How the engine tells them apart.** A `buy` or `sell` whose trade currency is CAD for
   a security whose `define_security` currency is not CAD is Case A. It is already
   expressible; this record adds its citation: every such row carries
   `R11.FX.INTEGRATED_CONVERSION`, whose golden text names the authority below and the
   pending-confirmation caveat.
4. **Not adopted:** adjustedcostbase.ca's older allowance for annual-average rates. CRA
   removed that wording; it is not implemented.

## Authority and its limits

- Direct support is **author guidance, not CRA**: adjustedcostbase.ca replies of
  22 Jan 2018 ("Your ACB of the USD$ would reflect the 1.5% conversion fee"), 2 Apr 2024
  ("you can simply use the CAD$ amount as the purchase price"), and, for sales,
  5 Oct 2015 (a conversion fee can be included "as a reduction in the proceeds") and
  21 Mar 2016 ("use the actual exchange rate used for the conversion when an actual
  conversion occurs"). The same author's 12 Mar 2017 reply advises against spread rates
  when no conversion occurs, which matches Case B.
- Official sources are consistent but **silent on an embedded retail spread**:
  ITA 261(1) (a rate "acceptable to the Minister"); Folio S5-F4-C1 paras 1.4–1.6
  (conditions for alternative rates); T4037 (2025) (commissions and legal fees are part
  of ACB; proceeds at the rate "in effect at the time of the sale"; an FX spread is never
  classified). No on-point CRA technical interpretation was found.
- Case B disposal timing: archived IT-95R para 13 (a disposal occurs "at the time funds
  in a foreign currency are used to make a purchase or a payment").
- Doc 05 carries this rule as Rule 11a, "Broker-integrated currency conversion (actual
  CAD outlay)", added 2026-11-29. This record remains the detailed citation.

URLs: <https://www.adjustedcostbase.ca/blog/calculating-adjusted-cost-base-for-foreign-currency-cash/>;
<https://www.adjustedcostbase.ca/blog/calculating-adjusted-cost-base-with-foreign-currency-transactions/>;
<https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-261.html>;
<https://www.canada.ca/en/revenue-agency/services/forms-publications/publications/t4037/capital-gains.html>;
<https://www.canada.ca/en/revenue-agency/services/forms-publications/publications/it95r/archived-foreign-exchange-gains-losses.html>.
