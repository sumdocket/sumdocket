as-of: 2025-12-31
summary: T1 2025

# R13-05: Canadian shares held outside Canada count toward T1135

Rule 13; CRA's Foreign Income Verification Statement page lists "shares of corporations
resident in Canada held outside Canada" as specified foreign property. Decisions 0030, 0038.

- **05-mech**: specified foreign property depends on where some property is held, not on
  its currency.
- **synth**: S1, a Canadian company priced in CAD and attested as *not* foreign property
  in itself, carried in at an ACB of $120,000 in A2, an account marked `location: foreign`.

What to check: maximum cost amount **$120,000**, `required` **true**, part **"A or B"**.
The same shares in a Canadian account would count $0 (the engine test covers that).
