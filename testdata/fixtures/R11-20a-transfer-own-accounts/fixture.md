as-of: 2025-12-31

# R11-20a: moving foreign cash between one's own accounts is not a disposition

Rule 11 (ITA 39(2): a gain arises on a disposition). Decision 0034.

- **05-mech**: foreign cash is property; moving it between the taxpayer's own accounts does
  not change what the taxpayer owns.
- **synth**: US$1,000 at a CAD cost of $1,400 in A1; US$600 moved to A2 (marked
  `foreign`) on 2025-05-01.

What to check: the transfer row changes nothing (units **1,000**, ACB **$1,400**), has no
disposition, no `fx` block and no rate (the fixture has no rates file at all), and cites
`R11.CASH.TRANSFER`. Where the cash sits matters only for the T1135 flag.
