as-of: 2025-12-31

# R7-01: a reinvested dividend adds its actual cost

Rule 7, Phantom/reinvested distributions and DRIPs (ITA 104(13), 104(21), 52, 47). Decision 0020.

- **05-ex**: "$100 dividend reinvested buys 5 shares at $20: add 5 shares/$100 ACB".
- **synth**: the opening holding (100 shares for $2,000) and the dates.

A DRIP purchase is entered as an ordinary `buy` with commission 0 (decision 0020). The
pool becomes **105 / $2,100**: the actual reinvestment cost, not a grossed-up dividend.
The dividend itself is income and is outside the capital ledger.
