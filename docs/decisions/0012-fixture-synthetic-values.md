# 0012 — Synthetic fixture values

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q15
- Kind: engine choice (test data, not tax behaviour)

## Decision

05's worked examples often omit dates, quantities and some amounts. Golden fixtures may
fill those gaps with synthetic values, provided that:

1. every output figure 05 states stays exactly as stated, and
2. each fixture header states its provenance: `05-ex` (05 worked example),
   `05-mech` (derived from 05 mechanics text) or `synth` (values chosen to satisfy an
   example), and which values are synthetic.

Specific value: **R3-01 sale proceeds are $1,500** (50 units, allocated ACB $600, gain
$900).

## Authority

04 §9 (golden fixtures are the public verifiability surface).
