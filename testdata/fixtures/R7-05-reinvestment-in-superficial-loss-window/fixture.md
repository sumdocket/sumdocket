as-of: 2025-12-31

# R7-05: a reinvested distribution inside the window is an acquisition

Rule 7, Phantom/reinvested distributions and DRIPs (ITA 104(13), 104(21), 52, 47). Rule 4. Decisions 0003, 0020.

- **05-mech**: reinvested units are acquisitions, like DRIP shares (05 rule 7).
- **synth**: hold 200 units (cost $2,000); sell 100 for $600 on 2025-06-16 (a $400 loss);
  4 units reinvested for $30 on the 2025-06-30 record date.

min(sold 100, acquired 4, held at end 104) = 4, so **$16** is denied. The pool goes from
100 / $1,000 to 104 / $1,030, then **$1,046** with the addition.
