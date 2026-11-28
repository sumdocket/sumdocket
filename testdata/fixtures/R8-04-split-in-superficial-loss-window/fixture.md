as-of: 2025-12-31

# R8-04: a split inside the superficial-loss window is not an acquisition

Rule 8, Splits and consolidations (CRA IT-65, archived; administrative). Rule 4 (ITA 54 "superficial loss").

- **05-mech**: a split changes the unit count of property already held; nothing is
  acquired.
- **synth**: 100 shares for $1,000; 50 sold for $300 on 2025-06-16 (allocated $500, a
  $200 loss); a 2:1 split on 2025-06-25, inside the window.

What to check: the shares held at the window's end come from before the sale, so nothing
was acquired in the window. Test (a) fails and the **$200 loss is allowed in full**. The
split takes the pool from 50 / $500 to **100 / $500**.
