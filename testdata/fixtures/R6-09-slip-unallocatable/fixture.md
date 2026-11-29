as-of: 2025-12-31
summary: T1 2025

# R6-09: a T3 box 42 not tied to one security

Rule 6, Part 7 C. Decisions 0020, 0045. **synth**: all values.

What to check:

- A consolidated slip with no security: box 42 **$7** cannot be allocated, status
  `unallocatable`; nothing is applied (the ledger still shows ACB **$985**).
- Its box 21 is a **−$5** loss, shown on line 17600.
- The 2026 slip is not part of the 2025 summary.
