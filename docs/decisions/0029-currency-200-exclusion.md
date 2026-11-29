# 0029 — The $200 foreign-currency exclusion applies to net gains and net losses

- Status: accepted (PR #5 research pass, 2026-11-28)
- Plan question: slice D (39(1.1) loss side)
- Kind: statute

## Decision

For an individual other than a trust, per tax year, across all currencies:

```
net        = currency gains − currency losses        (all ITA 39(2) amounts)
reportable = 0                 if |net| ≤ 200
           = net − 200         if net > 200
           = net + 200         if net < −200
```

ITA 39(1.1) computes the gain as A − (B + C) and the loss as D − (E + F), where C and F
are both $200 for an individual other than a trust. The exclusion is symmetric and works
on the annual net, not per transaction or per currency. It never touches gains on
securities priced in a foreign currency: those are ordinary dispositions (05 rule 11).

T4037 2025 states the same from the reporting side: foreign exchange gains or losses on
capital transactions are reported only if the net amount for the year is more than
$200.

Fixture R11-11 (net −300 reports −100) rests on the statute itself.

## Authority

ITA 39(1.1), 39(2); 05 rule 11; CRA T4037 (2025), "Foreign currencies".
