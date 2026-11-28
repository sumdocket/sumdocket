# 0031 — Rates file: Valet JSON only, published precision, command-line input, Bank of Canada only

- Status: accepted (PR #5 owner answers, 2026-11-28)
- Plan questions: slice D Q1, Q2, Q3, Q5, Q6
- Kind: engine choice
- Supersedes: the words "4-decimal" in decision 0024 point 2 (see point 2 below)

## Decision

1. **Format (Q1).** The engine reads the Bank of Canada Valet *observations* response in
   JSON, single-series or group, as specified in the slice D plan §1.2. CSV and XML are
   not accepted. There is one strict parser.
2. **Precision (Q2).** Each rate is used **exactly as published**, up to the 8-place
   input limit (decision 0015). A value with more places refuses the file. The Bank is
   authoritative for its own series' precision.

   Measurement, 2026-11-28: the `FX_RATES_DAILY` group from 2017-01-03 to 2026-11-27 has
   values with **4, 5 and 6 decimal places** (36,916, 15,563 and 6,745 observations).
   `FXUSDCAD` is always 4. So decision 0024's "exact 4-decimal Bank of Canada rate" is
   right for USD but not in general. Its point 2 is read as "exactly as published".
3. **Inputs, not store (Q3).** Rates files are passed on the command line (`-rates`,
   repeatable) and are never copied into the SQLite store in v0.1. Each translated amount
   records the SHA-256 of the file its rate came from, which is the audit trail. Nothing
   time-varying enters the store.
4. **Bank of Canada only (Q5).** Other published rates (05 Part 7 D) are not accepted in
   v0.1.
5. **Real sample (Q6).** `fx/testdata` holds one unmodified ten-business-day Valet
   download (`FXUSDCAD`, 2025-01-02 to 2025-01-15) as a format check, with an attribution
   line in `fx/testdata/README.md`. The Bank's terms of use (section 1, read
   2026-11-28) permit anyone to "freely use, copy, distribute and transmit" its website
   content, provided the Bank is attributed as the source, changes are indicated, and no
   endorsement is implied. Fixtures still use synthetic rates (decision 0012).

## Authority

05 rule 11, Part 7 D; decisions 0012, 0015, 0024. Bank of Canada, Terms of use, section 1
(read 2026-11-28).
