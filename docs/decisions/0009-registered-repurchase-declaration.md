# 0009 — Registered-plan repurchase declaration as a journal event

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q12
- Kind: engine choice; replaces the interactive prompt in 04 §5 / §13

## Decision

1. 04 §13 decided that v0.1 asks a yes/no question about registered-account repurchases
   when a superficial-loss window is open. That answer is recorded as a
   `RegisteredRepurchaseDeclaration` **journal event**, not an interactive prompt, so that
   state stays a pure function of events.
2. The declaration refers to a specific loss sale and states the **quantity** of
   identical property acquired in a registered plan (TFSA/RRSP/RRIF) by the taxpayer or a
   declared spouse in the window and held at its end. Zero is a valid explicit answer
   ("no").
3. Units declared as registered count toward `acquired` and `held_end` in decision
   0003's formula. The part of the denied loss attributable to them is **permanently
   denied** (`R04.SL.REGISTERED_PERMANENT`) and is **not** added to any taxable pool.
4. A loss sale whose window overlaps the period a declaration is needed for, and which
   has no declaration, is an error: `E.R04.DECLARATION_MISSING`. The engine does not assume
   "no", which could produce a confidently wrong final result.

## Open point for T14

Point 4's trigger is not yet precise: is the declaration needed only while the window is
open at the as-of date, or for every loss sale (an open window can never be checked
later without one)? This will be confirmed before T14.

## Authority

ITA 54 "superficial loss", 40(2)(g)(i); 05 rule 4 ("Registered-plan replacement: must
not create usable personal taxable ACB or a fictional later deduction"); 05 Part 7 B
("Registered-plan repurchases can mean permanent loss denial").
