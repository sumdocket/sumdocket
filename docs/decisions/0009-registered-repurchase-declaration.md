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
4. **Every loss sale needs a declaration** (confirmed 2026-11-28), whether or not its
   window is still open at the as-of date. The engine cannot see registered accounts even
   after a window closes, so treating a missing declaration as "no" would still be a
   guess. A loss sale with no declaration is `E.R04.DECLARATION_MISSING`.
5. Scope of point 4: it applies to dispositions that produce a capital loss in the
   capital ledger. A business-classified sale is excluded from the capital ledger
   (decision 0005, 05 rule 1), so rule 4 never reaches it and it needs no declaration.
   A sale at a gain or break-even needs none either.
6. Every loss-sale golden fixture carries a declaration. The plan's fixtures use quantity
   `0` ("no registered repurchase") unless they test the registered case.

## Authority

ITA 54 "superficial loss", 40(2)(g)(i); 05 rule 4 ("Registered-plan replacement: must
not create usable personal taxable ACB or a fictional later deduction"); 05 Part 7 B
("Registered-plan repurchases can mean permanent loss denial").
