# Sumdocket v0.1 slice C — Corporate reorganizations: Task Breakdown

Status: **implemented** (tasks C1–C9 on PR #9), after approval with amendments (PR #9
review, 2026-11-29). The answers and the review's amendments are in §7.0 and decisions
0046–0049. Where this plan and a decision record disagree, the record wins. Differences
found while building, all recorded in the decisions:

- `elected_transfer` names the account only (its owner is the taxpayer) and is entered in
  CAD (0048 point 5).
- A loss sale whose window contains a reacquisition later replaced by a corporate action
  is refused (`E.R04.SUBSTITUTED_PROPERTY`): rule 4 tests the substituted property, which
  is not traced (0047 point 4). One declaration serves every taxpayer with a loss on a
  taxable exchange.
- FMVs, when given, must be greater than zero. R9-07 uses an ACB of $400 so that the boot
  floor, not (c.1), sets the amount. Fixtures R9-18 (taxable exchange) and R9-19
  (election-out) were added.

Scope (decision 0019; 04 §4 and §12; v0.1-remainder §2): 05 rule 9 (the five rollover
routes: ITA 51, 85.1, 86, 87, 85) and rule 10 (foreign spin-offs, ITA 86.1). This is the
last slice of v0.1.

Binding decisions: 0025 (a corporate action is one event carrying all its facts; a
missing fact is refused; never a zero basis or an even split when FMVs are missing),
0005 (classification), 0007 (recognition date), 0010 (oversell), 0015 (exact
arithmetic), 0020 (per-unit shape for security-wide events), 0021 (cash in lieu of a
fraction is its own disposition), 0024/0033 (foreign amounts at their own date's rate),
0034 (foreign cash pools), 0038 (holdings by account for T1135).

Sources read for this plan: 05 rules 2, 3, 4, 8, 9, 10, 11, Part 7 A and E; 04 §2, §4;
decisions above; and the statute, each section cited where it is used (Justice Laws,
consolidated text, read 2026-11-29).

---

## 1. What the statute says, route by route

The mechanics below are the statute's, not the plan's. Where the statute or 05 leaves a
choice, §7 asks.

| Route | When it applies (conditions the engine cannot check, so the user attests them) | Effect on the holder |
|---|---|---|
| **51 conversion** (05 rule 9A) | Shares received from the **same** corporation in exchange for another of its shares, or for its bond/debenture/note whose terms allow the exchange; capital property; **no consideration other than the share** (51(1)). Not where 85(1), 85(2) or 86 applies (51(4)). | **Not a disposition** (51(1)(c)). Cost of each new class = old ACB × that class's FMV / FMV of all new shares (51(1)(d)). |
| **85.1 share-for-share** (rule 9B) | A **Canadian** purchaser issues shares of **one** class for capital-property shares of a taxable Canadian corporation; arm's length; vendor does not control the purchaser or own over 50% of it by FMV; **no consideration other than those shares**; no 85 election (85.1(2)). | Disposed of at ACB, new shares cost = old ACB (85.1(1)(a)), **unless** the vendor reports a gain or loss on the return for that year (the election-out). |
| **85.1(5) foreign share-for-share** (rule 9B) | Same pattern between **non-Canadian** corporations, with 85.1(6)'s conditions (arm's length, no control, shares-only consideration). 05: "a US tax-free label is insufficient." | Same as 85.1(1), including the election-out. |
| **86 capital reorganization** (rule 9C) | In a reorganization of capital, the holder disposes of **all** shares of a class it owns and receives property that **includes** other shares of the **same** corporation (86(1)). Not where 85(1)/(2) applies (86(3)). | Non-share consideration ("boot") costs its FMV (86(1)(a)). New shares cost (old ACB − boot FMV), allocated by relative FMV among new classes (86(1)(b)); never below zero. Proceeds = cost of new shares + boot (86(1)(c)), so a gain arises only when boot exceeds ACB. |
| **87(4) amalgamation** (rule 9D) | Shares of a predecessor held as capital property; **only** shares of the new corporation received (87(4)). | Disposed of at ACB; new shares' total cost = old ACB, allocated by relative FMV of the new classes. |
| **85 elected transfer** (rule 9E) | Eligible property (a capital-property share qualifies, 85(1.1)(a)) transferred to a taxable Canadian corporation for consideration **including** its shares, with a **joint** election in prescribed form, filed by the deadline in 85(6). 05: "Do not assume the issuer filed the shareholder's election." | Proceeds = elected amount (85(1)(a)), adjusted in the statute's order (§1.1). Boot costs the lesser of its FMV and a pro-rata share of the property's FMV (f); preferred shares the lesser of their FMV and a pro-rata share of (proceeds − boot) (g); common shares the rest, pro rata (h). |
| **86.1 foreign spin-off** (rule 10) | Distribution on **all** the holder's common shares, solely of common shares the distributor owned; both corporations US-resident (or a prescribed treaty country) and never Canadian-resident; widely held and traded; tax-free to US holders; the distributor filed information with CRA within six months; **and the taxpayer files a written election with the return** (86.1(2)). | Not income (86.1(1)). Original shares' cost reduced by A × B/C (A = their cost, B = spin-off FMV, C = original + spin-off FMV, both immediately after); spin-off shares cost the amount of the reduction (86.1(3)). |

### 1.1 Route 85: the order of the elected-amount rules

85(1)(b) is expressly "subject to paragraph (c)", and 85(1)(e.3) resolves (c.1) against
(b) by taking the greater. So, for capital property:

1. **Ceiling (c):** an elected amount above the property's FMV becomes that FMV.
2. **Floor (c.1):** an elected amount below the lesser of FMV and cost amount becomes that
   lesser amount.
3. **Boot floor (b):** an elected amount below the boot's FMV becomes the boot's FMV,
   **subject to (c)**: it never exceeds the property's FMV.
4. **(e.3):** when (c.1) and (b) both apply, the elected amount is the greater of the two.

The engine applies them in that order and shows every adjustment on the row (fixtures
R9-15, R9-16).

### 1.2 FMV timing

Each FMV input is taken at the moment its section names: received shares' FMV
"immediately after" the exchange (51(1)(d), 86(1)(b), 87(4)), the spin-off and original
shares' FMV "immediately after the distribution" (86.1(3)), and, for route 85, the
transferred property's and the boot's FMV "at the time of the disposition" while
preferred and common shares' FMV is "immediately after the disposition" (85(1)(c),
(f)–(h)). The event-file spec documents this for every FMV field.

Benefit rules: 51(2), 86(2), 87(4) and 85(1)(e.2) change the result when part of the
value is "a benefit that the taxpayer desired to have conferred on a person related to
the taxpayer". That needs facts about related persons and FMV before and after; Q5.

---

## 2. The event model (proposed)

Three new kinds. All are recognised on their **effective date** (0007).

### 2.1 `reorganization`: routes 51, 85.1, 85.1(5), 86, 87

Security-wide and per unit, like `split` and `return_of_capital` (0020): one event for
everyone holding the old security on the effective date.

```json
{"kind":"reorganization","route":"86","security":"S1","date":"2025-06-02",
 "currency":"CAD",
 "receive":[
   {"security":"S2","units_per_old":"1","fmv_per_unit":"40"},
   {"security":"S3","units_per_old":"0.5","fmv_per_unit":"20"}],
 "boot_per_old":"2",
 "attest":"Information circular of 2025-04-15, section 4.2: section 86 applies; no benefit to related persons"}
```

- `route`: `51`, `85.1`, `85.1(5)`, `86` or `87`, chosen from the transaction documents
  (0025).
- `receive`: each new security, its units per old unit, and its FMV per unit immediately
  after (FMV is needed only when there are two or more classes, or for the 85.1 election
  out; Q3).
- `boot_per_old`: non-share consideration per old unit, at FMV (cash or anything else).
  Allowed only on route 86 (51, 85.1 and 87 require shares only; Q4).
- `attest`: free text naming the document that establishes the route and its
  conditions. Required, never empty: the engine cannot check arm's length, control or
  residence, so the user says where they read it (05 Part 7 A, E).
- Every holding pool of the old security is closed; each new security's pool receives
  units and ACB per the route's formula. New units go to the same accounts in proportion
  (T1135 by account, 0038).

### 2.2 `elected_transfer`: route 85

Per taxpayer, because the elected amount belongs to one taxpayer's joint election:

```json
{"kind":"elected_transfer","taxpayer":"T1","account":"A1","security":"S1",
 "date":"2025-06-02","units":"100","currency":"CAD",
 "fmv":"1600","elected_amount":"1000",
 "receive":[{"security":"S9","units":"100","fmv":"1600","type":"common"}],
 "boot":"0",
 "attest":"T2057 filed jointly 2025-09-30"}
```

The engine applies 85(1)(a)–(c.1) and (f)–(h) exactly and shows any clamp on the row.

### 2.3 `spin_off`: route 86.1, and other spin-offs (Q8, Q9)

```json
{"kind":"spin_off","security":"S1","date":"2025-07-01","currency":"USD",
 "receive":{"security":"S4","units_per_old":"0.25","fmv_per_unit":"30"},
 "original_fmv_per_unit":"120",
 "attest":"Issuer's Form 8937 and CRA 86.1 information filing"}
```

Plus a per-taxpayer `spin_off_election` event (taxpayer, the spin-off's seq, the year
filed), because the 86.1 election is each taxpayer's own. Without it the engine does not
apply 86.1 (Q8).

### 2.4 Holder-specific elections on `reorganization`

The 85.1 election-out (reporting the gain instead of rolling over) is per taxpayer: a
`rollover_election_out` event referencing the reorganization's seq (Q6).

---

## 3. Engine behaviour (proposed)

- **One shared core:** close the old pool, then for each received security add units and
  ACB, with a disposition row on the old pool showing proceeds, ACB and gain (zero under
  a full rollover; the boot gain under 86; the clamped gain under 85).
- **Route 51** writes no disposition (51(1)(c)): the old pool shows a "converted" row.
- **Rounding:** exact; per-class costs are exact fractions of ACB (0015). New units
  that are not whole stay fractional; cash in lieu of a fraction is a separate
  `fractional_cash` event afterwards (0021; Q10).
- **Foreign currency:** FMVs used only as ratios need no translation. Boot in a foreign
  currency is translated at the effective date and acquires foreign cash (0033, 0034),
  as a foreign return of capital does today.
- **Refusals** (all `E.R09.*`/`E.R10.*`, wording in §7): no holding on the effective date;
  a received security not defined; two or more classes without FMVs; boot on a route
  that forbids it; a missing or empty `attest`; an 85 elected amount without the
  property's FMV; a spin-off FMV missing; business-classified units (excluded rows, as
  for ROC, 0005).
- **Superficial loss:** a rollover produces no loss (a loss-producing 85 election is
  refused; §7.0, Q11). A taxable exchange (Q7) can; the new
  shares are not identical property to the old (different corporation or class), so rule
  4 runs as for any sale against later acquisitions of the old security only (Q11).
- **Year summary:** boot gains and taxable exchanges are dispositions on Schedule 3's
  shares lines; 86.1 and rollovers at ACB show as zero-gain rows so the record of 05
  rule 20 is complete.

---

## 4. Packages

`event` (3–5 kinds), `eventfile`, `journal` (references: securities, the taxpayer,
referenced seqs), `engine` (new `rule9.go`, `rule10.go`), `cite` (codes R09.* and
R10.*), `ledger` (row fields for allocations and clamps), CLI output, docs.

---

## 5. Tasks (after §7 is answered)

Each task: tests first, gofmt, lint, CI green on all three OSes, self-review, one commit.

- **C1. Decisions** 0046 onward.
- **C2. Events and file format** for the kinds §7 approves; strict parsing, validation,
  journal references, docs/event-file-format.md.
- **C3. Shared core and routes 51, 85.1, 85.1(5), 87:** ACB carried and allocated by
  relative FMV; per-account units; refusals.
- **C4. Route 86:** boot cost, allocation of ACB − boot, gain when boot exceeds ACB,
  foreign boot.
- **C5. Route 85:** elected amount and its three clamps; (f), (g), (h) allocation.
- **C6. Route 86.1** and the election event; the non-elected or ineligible path per Q8.
- **C7. Taxable exchange** (if Q7 approves) and the 85.1 election-out (Q6).
- **C8. Interplay:** T1135 holdings by account, rule 4, year summary, CLI output,
  importer report hints (Questrade `DIS`/`NAC`/`LIQ` flags point to the new events).
- **C9. End-to-end and robustness:** mutation tests on the new kinds; README rules table.

---

## 6. Fixtures

**05-ex** = 05's worked example; **synth** = values chosen here.

| ID | Source | Input | Expect |
|---|---|---|---|
| R9-01 | 05-ex 9A | $1,000 ACB convertible, exchanged solely for 50 shares | New pool 50 / **$1,000** ($20 each); old pool closed; no disposition |
| R9-02 | 05-ex 9B | $1,000 ACB for buyer shares worth $1,600 | Deferred gain $600 not reported; new ACB **$1,000** |
| R9-03 | 05-ex 9C | Old ACB $1,000; $200 cash plus new shares | New shares **$800**; cash cost $200; gain $0 |
| R9-04 | synth (86(1)(c)) | Old ACB $150; $200 cash plus new shares | New shares **$0**; gain **$50** reported |
| R9-05 | 05-ex 9D | Old ACB $1,200; new classes worth 3:1 | **$900 / $300** |
| R9-06 | 05-ex 9E | ACB $1,000 / FMV $1,600, shares only, elected $1,000 | No gain; new cost **$1,000** |
| R9-07 | synth (85(1)(b)) | Elected $500 with $700 boot | Elected deemed **$700**; gain shown with the clamp |
| R9-08 | synth (85(1)(c)) | Elected $2,000 above FMV $1,600 | Deemed **$1,600** |
| R9-09 | synth (85(1)(g)–(h)) | Preferred and common received | Preferred at lesser of FMV and pro-rata share; common gets the rest |
| R9-10 | synth | Two taxpayers and two accounts hold the old security | Each pool rolled; units per account (T1135) |
| R9-11..14 | synth | Missing FMV with two classes; boot on 85.1; empty `attest`; undefined new security | Refused, each with its code |
| R9-15 | synth (85(1)(c.1), (b), (e.3)) | ACB and cost amount $500, FMV $1,600, elected $400, boot $700 | (c.1) gives $500, (b) gives $700, (e.3) takes **$700**; gain **$200**; both adjustments shown |
| R9-16 | synth (85(1)(b) subject to (c)) | FMV $1,600, elected $1,000, boot $2,000 | Boot floor capped by the ceiling: **$1,600** |
| R9-17 | synth (Q11 amendment) | FMV $800 below ACB $1,000, elected $800 | Refused: a loss-producing 85 election (known limitation) |
| R10-01 | 05-ex 10 | Old ACB $1,000; FMVs after: parent $800, spun $200; elected | **$800 / $200**; no income |
| R10-02 | synth | Same, no election | Per Q8 |
| R10-03 | synth | USD FMVs | Ratio only: same split; no translation needed |

---

## 7. Questions

### 7.0 Answers (PR #9 review, "approve all with these edits")

All twelve recommendations are approved, with these amendments and additions:

- **Q3:** the FMV requirements are statutory (87(4)(b), 86(1)(b), 86.1(3)); the event
  input spec states each FMV's timing (§1.2).
- **Q4:** shares-only consideration is the statute's condition for 51, 85.1 and 87(4),
  not only policy.
- **Q6:** an election-out means 85.1 does not apply at all: an ordinary disposition at
  the FMV of the shares received.
- **Q8:** confirmed. 86.1(1)(b) keeps eligible distributions out of 52(2), so without
  the election the spin-off shares cost their FMV under 52(2). **Scope note:** slice C
  implements only 52(2) for a non-elected or ineligible spin-off; 52(3) stock dividends
  and the corporate-class reinvested distributions that 0020 point 7 left out remain out
  of scope.
- **Q11 (amended):** route 85 can realize a loss. With FMV below ACB the (c.1) floor pins
  the elected amount at FMV, and the engine cannot see the transferee to run the
  40(2)(g) affiliated-person analysis that would usually deny it. **v0.1 refuses a
  loss-producing 85 election** with its own code, recorded as a known limitation (R9-17).
- **Q12:** 51 is shares-only in v0.1. **Future scope, recorded:** 87(6) (bonds and
  debentures on amalgamation, at ACB where maturity amounts match) and debt under 51.
- **Clamp order for route 85** pinned in §1.1, with fixtures R9-15 and R9-16.
- **85(1)(f)–(h)** quoted verbatim on PR #9 from the consolidation current to
  2026-11-12. The consolidation has no paragraph (f.1).
- **53(2)(g.1)** adjustments (51(1)(d.1)–(d.2), 86(4)) are **out of scope for v0.1**:
  they arise in flow-through contexts. An event cannot carry them, so no input can need
  them silently.

1. **Route 85 in v0.1.** It is a joint election with the corporation, which portfolio
   investors rarely make. Doc 04 lists it in v0.1. **Recommend: include it** as the
   per-taxpayer `elected_transfer` (§2.2). The statute's clamps are exact and testable.
   The alternative is to defer it to v0.2.
2. **Event shape.** **Recommend:** security-wide, per-unit `reorganization` and
   `spin_off` events (like `split` and `return_of_capital`); per-taxpayer events only for
   what belongs to one taxpayer (the 85 election, the 86.1 election, the 85.1
   election-out). This matches 0020 and 0025.
3. **FMVs.** **Recommend:** require FMV per unit for every received class whenever there
   are two or more classes (the allocation needs it), and for the spin-off (86.1(3)).
   With one class and no boot, FMV is optional, since all ACB goes to that class. Issuers
   often publish **allocation percentages** rather than FMVs. Should the engine accept
   those percentages in place of FMVs? **Recommend: yes**, as an alternative field with
   a required source, since they come from the issuer's own FMVs. The percentages must
   sum to exactly 100.
4. **Boot on rollover routes.** 51(1), 85.1(2)(d) and 87(4) require shares-only
   consideration. **Recommend: refuse boot on those routes** and point the user to route
   86 or to a taxable exchange (Q7). Cash in lieu of a fraction stays a separate
   `fractional_cash` event (0021), which is how brokers report it.
5. **Benefit to a related person** (51(2), 86(2), 87(4), 85(1)(e.2)). These need facts
   about related persons and FMV before and after. **Recommend:** the `attest` text must
   confirm no benefit to a related person, and the engine does not model the gift-portion
   rules in v0.1 (refused by scope, like rule 17). Portfolio reorganizations of public
   companies do not involve them.
6. **85.1 election-out.** A vendor may report the gain instead of rolling over. **Recommend:**
   support it with a per-taxpayer `rollover_election_out` event that turns that
   taxpayer's exchange into a disposition at the FMV of the shares received, whose cost
   is then that FMV. It needs the FMV per unit.
7. **Taxable (non-rollover) exchanges.** Cash-and-share takeovers are common, and 05
   says 85.1 is "not universal for cash-plus-stock". Today the user would have to enter
   a sell and a buy at FMV by hand. **Recommend:** add route `taxable` to
   `reorganization`: a disposition at the FMV of everything received, with each new class
   costing its FMV, cited to 05 rule 2 and ITA 40(1). This is ordinary disposition
   arithmetic, not a new tax rule. The alternative is to document the sell + buy pattern.
8. **Spin-off without an 86.1 election, or ineligible.** 05: "Without relief, ordinary
   foreign-distribution income/cost rules apply." ITA 52(2) gives property received as a
   dividend in kind a cost equal to its FMV. **Recommend:** the spin-off shares cost
   their FMV, the original ACB is unchanged, and the year summary notes a dividend in kind
   (income, outside the capital ledger) the user must report. This is the one place the
   plan relies on 52(2), which 05 does not quote, so I am asking rather than assuming.
9. **Domestic spin-offs.** 05: "Domestic spin-offs follow their actual legal structure;
   do not run them through foreign 86.1 automatically." They are usually an 86
   reorganization (often with an 85.1 step). **Recommend:** enter them as the route(s)
   the issuer's tax notice names, using `reorganization` with the issuer's allocation
   percentages (Q3). `spin_off` is reserved for 86.1.
10. **Fractions.** New units can be fractional (for example 0.5 per old unit). **Recommend:** keep
    them exact and fractional, as splits do today; cash in lieu follows as its own
    `fractional_cash` event (0021).
11. **Superficial loss.** A rollover produces no loss. Under a taxable exchange (Q7) a
    loss can arise; the new shares are a different property, so **recommend:** rule 4 runs
    as for any sale of the old security, and the received shares are not treated as
    identical or substituted property. A substituted-property argument would need facts
    the engine cannot verify; this is recorded as a known limitation.
12. **Route 51 with debt.** 51 also covers convertible bonds and debentures. The engine
    has no rules for debt (interest, discounts, 51.1). **Recommend:** support share-to-share conversions only
    in v0.1, and refuse a bond as the old security by scope.
