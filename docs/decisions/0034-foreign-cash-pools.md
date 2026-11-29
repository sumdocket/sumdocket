# 0034 — Foreign cash pools: scope, own-account transfers, mixed-currency commissions

- Status: accepted (PR #5 owner answers, 2026-11-28)
- Plan questions: slice D Q10, Q12
- Kind: engine choice

## Decision

1. **One pool per taxpayer per currency (Q12)**, across all the taxpayer's taxable
   accounts. This is identical-property averaging on the same terms as securities
   (05 rule 3). Registered accounts stay out.
2. **Own-account transfers are not dispositions.** Moving US$5,000 from one of the
   taxpayer's taxable accounts to another changes where the cash is, not what the
   taxpayer owns. Modelling it as a payment plus a receipt would realize a currency gain
   or loss that never happened. So slice D adds a `foreign_cash_transfer` event (from
   account, to account, currency, amount, date). It has no ACB or gain effect, no
   exchange rate, and records no disposition.

   It is needed in v0.1, not deferred, because T1135 counts cash by account location
   (decision 0030). A transfer from a `canada` account to a `foreign` account changes the
   specified-foreign-property cost amount without any disposition. Both accounts must
   belong to the same taxpayer; a transfer to anyone else is refused (`E.EVENT.INVALID`).
3. **Mixed-currency commissions (Q10).** A commission in a currency other than the
   trade's is refused (`E.EVENT.INVALID`) until an importer shows the case.

## Authority

ITA 47(1), 39(2); 05 rules 3, 11, 13; decisions 0010, 0030.
