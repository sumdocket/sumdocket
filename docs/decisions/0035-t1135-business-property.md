# 0035 — T1135 refuses when business-classified property would count

- Status: accepted (PR #5 owner answers, 2026-11-28)
- Plan question: slice D Q15
- Kind: engine choice (refusal)

## Decision

If a business-classified security (decision 0005) would otherwise count toward the
specified-foreign-property cost amount, the T1135 block of the year summary is refused
with `E.R13.BUSINESS_PROPERTY`. This applies when the security is marked
`specified_foreign_property`, or is held in a `foreign` account. The refusal names the
securities. The rest of the summary still computes.

The reason: specified foreign property under ITA 233.3(1) does not include "a property
used or held exclusively in carrying on an active business" (CRA's wording on its
Foreign Income Verification Statement page). Business-classified securities sit outside the capital
ledger (rule 1), but a trading account is not obviously an active business. That is a
fact about the taxpayer's affairs that the engine cannot decide.

## Authority

ITA 233.3(1) ("specified foreign property", exclusion for active business property);
05 rules 1, 13; decisions 0005, 0030.
