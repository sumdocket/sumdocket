as-of: 2025-12-31
summary: T1 2025

# R11-10: a net currency gain of $200 or less reports nothing

Rule 11 (ITA 39(1.1); T4037: "If the net amount is $200 or less, there is no capital gain
or loss"). Decisions 0029, 0036.

- **05-mech**: the $200 annual net exclusion for individuals.
- **synth**: US$1,000 at a CAD cost of $1,300, converted for C$1,450: a $150 gain.

What to check: `currency` shows the $150 gain, all of it excluded; reportable **$0**;
`net_gain_or_loss` **$0**. Schedule 3 has **no line 6**: there is nothing to report there.

T1135: the USD sits in A1, attested as in Canada (`location: canada`), so the cost amount of
specified foreign property is **$0** all year and the form is **not required** (decision 0038).
