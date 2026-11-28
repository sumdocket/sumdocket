# 0020 — Distributions: record date, per-unit return of capital, DRIPs, reinvestments

- Status: accepted (PR #2, 2026-11-28); point 6 added the same day
- Plan questions: Q4, Q5, Q6, Q7
- Kind: engine choice (input shape and dates; 05 Part 7 C and F)

## Decision

1. **The record date drives everything** for a distribution. It is the event's journal
   (recognition) date: it sets the processing order and the rule pack, and the units it
   applies to are the units held on that date. A payment date may be stored, but it is
   not used: entitlement is what ties a distribution to units, and payment timing only
   matters for cash ledgers.
2. **Return of capital is entered per unit.** The engine multiplies the per-unit amount
   by the units held on the record date. Total-only hand entry is refused, because 05
   warns that annual totals are unsafe when trades happened during the year. Slice E
   importers may convert a broker's applied total into the per-unit shape only where the
   broker applied it to the actual holding.
3. A return of capital on a security with **no units held** on the record date is
   refused with `E.R06.NO_HOLDING`.
4. **A DRIP purchase is an ordinary `buy`** with commission 0. It has the same ACB effect
   and is already a rule 4 acquisition. There is no separate `drip` kind; an importer may
   record provenance for display later.
5. **A reinvested ("phantom") distribution followed by a consolidation is two events:**
   a `reinvested_distribution`, then a separate `split`. They are two real actions with
   their own dates. A combined event would duplicate the split logic and presume the
   ratio.

6. **A reinvested distribution is entered per account, like a buy:** account, security,
   record date, units issued and amount reinvested. That is what brokers report for one
   distribution. The units issued depend on the reinvestment price, so a per-unit form
   would need ratios that cannot be written in 8 decimals. It adds actual cost and units
   to the pool and counts as a rule 4 acquisition, like a DRIP (05 rule 7). It is one
   distribution, not an annual total, so point 2's per-unit rule does not apply to it.

## Authority

ITA 53(2)(h)(i.1), 104(13), 104(21), 52, 47; 05 rules 6 and 7, Part 7 C and F.
