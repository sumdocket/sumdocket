# 0036 — Schedule 3, 2025: foreign currency on line 6 with actual proceeds

- Status: accepted (PR #5 owner answers, 2026-11-28)
- Plan question: slice D Q16 (and Q11)
- Kind: engine choice following CRA's guide; one presentation question stays open

## Decision

1. For 2025, foreign currency gains and losses go in the line 6 section, "Bonds,
   debentures, promissory notes, and other similar properties" (T4037 2025).
   - **Line 15199:** the year's total CAD proceeds of currency dispositions, not 0.
     T4037's instruction is "Enter your total proceeds on line 15199 and your total
     gain or loss on line 15300", and every example found fills in actual proceeds.
     Decision 0023's zero proceeds for a return-of-capital excess does not carry over:
     that case comes from a deeming rule, while a currency disposal realizes a real CAD
     amount.
   - **Line 15300:** the reportable amount after the $200 exclusion (decision 0029). T4037
     says to "only report the amount of your net gain or loss for the year that is more
     than $200".
   - A year whose currency net is within ±$200 has nothing to report on line 6.
2. **Known consequence: the proceeds can be large.** Every purchase made with foreign
   cash is a disposition of that currency (archived IT-95R para 13 covers funds "used to
   purchase a negotiable instrument or some other asset"). An active USD trader's line
   15199 therefore approaches their yearly USD purchases, beside a small line 15300. No
   published example shows a high-volume filed form, so this presentation is supported
   inference, not a verified CRA example. Nothing found supports capping it or
   substituting a net figure.
3. **Open: how the $200 relief appears on the form.** No authority says whether it is an
   adjustment row or a computed excess. The engine outputs the actual proceeds and the
   reportable figure, each with citations, and flags this form-mapping question as open
   in the year summary.
4. **2026** has no verified guide, so the 2026 Schedule 3 output stays refused (decision
   0023). Once slice D task D5 lands this mapping, the 2025 refusal for years with
   reportable currency gain or loss is lifted.

## Authority

ITA 39(1.1), 39(2); 05 rules 11, 20; CRA T4037 (2025), line 6 and "Foreign currencies";
archived IT-95R para 13; CRA TI 2020-0865921E5 (via taxinterpretations.com, from the PR #5
research pass); decisions 0023, 0029.
