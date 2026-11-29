as-of: 2025-12-31
summary: T1 2025

# R13-04: a held security without a foreign-property attestation refuses the flag

Rule 13; decisions 0030, 0038.

- **05-mech**: whether property is specified foreign property needs facts (a foreign
  listing or currency does not decide it).
- **synth**: S1, priced in USD (which makes the flag relevant), held all year, with no
  `specified_foreign_property` in its definition.

What to check: there is no `t1135` block; `t1135_refused` has **E.R13.SFP_UNDECLARED** and
names S1. The rest of the summary is computed as usual.
