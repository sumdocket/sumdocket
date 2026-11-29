as-of: 2025-12-31

# R9-17: an 85(1) transfer at a loss is refused

Decision 0048 point 3 (PR #9 amendment to Q11): a known limitation.

- **synth**: every value: ACB $1,000, FMV $800, elected $800.

(c.1) floors the elected amount at the lesser of FMV and cost amount, $800, below the
ACB: a $200 loss. 40(2)(g) usually denies a loss on a transfer to an affiliated
corporation, and the engine cannot see the corporation, so it refuses.
