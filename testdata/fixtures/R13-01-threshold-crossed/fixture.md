as-of: 2025-12-31
summary: T1 2025

# R13-01: foreign property costing more than $100,000 at any time requires T1135

Rule 13 (ITA 233.3; CRA "Questions and answers about Form T1135"). Decisions 0030, 0038.

- **05-ex**: "foreign shares ACB $75,000 + foreign bank deposits CAD cost $35,000 = $110,000:
  threshold crossed even if sold by year-end."
- **synth**: the shares are S1, a non-resident corporation's shares attested as
  specified foreign property, held at a Canadian broker (A1); the deposit is US$25,000 in a
  foreign bank account (A2, `location: foreign`). Both are carried in on 2024-12-31.
  The shares are sold for C$80,000 on 2025-06-02, and the USD converted for exactly its
  C$35,000 cost on 2025-09-02.

What to check: `t1135` shows a maximum cost amount of **$110,000** on **2025-01-01**,
`required` **true** and part **"A or B"** (more than $100,000 but under $250,000), even
though nothing is held at year end. The shares count wherever they are held; the deposit
counts because its account is outside Canada. The sale's $5,000 gain and the currency
block (a $0 net) are reported as usual.
