as-of: 2025-12-31

# R7-03: a DRIP purchase inside the window is an acquisition

Rule 7, Phantom/reinvested distributions and DRIPs (ITA 104(13), 104(21), 52, 47). Rule 4 (ITA 54 "superficial loss"). Decisions 0003, 0020.

- **05-mech**: "DRIP shares are real acquisitions for the superficial-loss window".
- **synth**: hold 200 shares (cost $2,000); sell 100 for $600 on 2025-06-16 (a $400 loss);
  a DRIP buys 2 shares for $13 on 2025-06-30, inside the window.

What to check: min(sold 100, acquired 2, held at end 102) = 2, so **$8** of the loss is
denied ($400 × 2 / 100) and $392 is allowed. The $8 is added to the pool after the DRIP
purchase: 102 / $1,013 + $8 = **$1,021**.
