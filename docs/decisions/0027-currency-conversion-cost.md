# 0027 — Cost of foreign currency bought or sold for Canadian dollars

- Status: accepted (PR #5 research pass, 2026-11-28)
- Plan question: slice D Q8
- Kind: engine choice (statutory reasoning; no CRA text addresses it directly)

## Decision

1. When a broker or bank converts **Canadian dollars into a foreign currency** and both
   amounts are known, the cost of the foreign currency is the **CAD actually paid**.
   For example, US$1,000 bought for C$1,370 has a cost of C$1,370, whatever the Bank of
   Canada rate was that day.
2. When foreign currency is **converted into Canadian dollars**, the proceeds of the
   foreign currency are the **CAD actually received**.
3. A conversion **between two foreign currencies** (USD to EUR) has no CAD leg. Both legs
   are translated at the Bank of Canada rate for the conversion date (decision 0024).
   The CAD amount of the currency given up is the proceeds; the same CAD amount is the
   cost of the currency received.
4. This does not generalize. Foreign currency received **from a sale, a dividend or a
   return of capital** has no actual CAD leg. It enters the cash pool at the
   BoC-translated amount (slice D plan §2.2).

## Why

ACB is the cost to the taxpayer (ITA 54). Subsection 261(2)(b) translates amounts
**expressed in a foreign currency**; on a CAD conversion, the CAD leg is already Canadian
dollars and needs no translation. Commentary does the same: adjustedcostbase.ca's worked
example records USD 91,920 bought for CAD 100,000 at an ACB of CAD 100,000.

This is statutory reasoning plus commentary, not CRA guidance. Folio S5-F4-C1 was read
on 2026-11-28 and does not address conversions of Canadian dollars into a foreign
currency. It speaks only of translating foreign amounts at the rate for "the day on
which the relevant amount arises" (¶1.3, ¶1.8).

## Authority

ITA 54 (adjusted cost base), 261(2)(b); 05 rule 11. Commentary: adjustedcostbase.ca
(worked example), as found in the PR #5 research pass. Checked against: CRA Folio
S5-F4-C1 ¶1.3, ¶1.8 (silent on this point).
