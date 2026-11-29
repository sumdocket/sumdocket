# 0032 — A gap between published rates longer than 10 days refuses

- Status: accepted (PR #5 owner answers, 2026-11-28; measurement added the same day;
  point 3 confirmed by the owner 2026-11-29)
- Plan question: slice D Q4
- Kind: engine choice (refusal); the limit comes from measured Bank data

## Measurement

On 2026-11-28 the engine's maintainers downloaded `FX_RATES_DAILY` (27 series) and
`FXUSDCAD` from 2017-01-03 to 2026-11-27 and measured the calendar days between
consecutive observations of each series.

- **Ordinary gaps:** for every series except two, the longest gap is **5 days**: a
  Christmas holiday plus a weekend (for example 2025-12-24 to 2025-12-29). The `FXUSDCAD`
  gap counts over 2,470 observations are: 1 day ×1,936, 2 ×15, 3 ×433, 4 ×80, 5 ×6.
  The single-series file matches the group exactly.
- **Two discontinued and resumed series:** `FXTHBCAD` and `FXMYRCAD` have no
  observations from 2019-12-31 to 2026-05-01, a gap of **2,313 days**. The Bank stopped
  publishing these currencies and resumed in May 2026. No rate was quoted at all in
  between.
- **Ended series:** for example `FXVNDCAD`, last observed 2019-12-31. That is handled by
  the after-last-observation refusal (plan §1.4), not by this limit.

## Decision

1. The limit is per series: N = max(2 × observed maximum ordinary gap, 10) = max(2 × 5,
   10) = **10 calendar days**.
2. A leg whose date falls in a gap longer than N, between two observations, is refused
   with `E.R11.RATE_GAP`. It never falls back to the closest preceding day.
3. **The limit never fires on an ordinary Bank holiday gap**; the longest seen in ten
   years is half the limit. It fires on the THB and MYR gap, and that is correct:
   05 rule 11's closest-preceding rule applies "where a rate is ordinarily quoted but
   absent that day", and from 2020 to April 2026 these rates were not quoted at all.
   Translating a 2023 baht amount at the 2019-12-31 rate would be wrong. That is why
   this is a refusal and not the warning row the owner allowed for a limit that could
   fire on legitimately quoted data: this is a series the Bank stopped quoting, not a
   long gap in a quoted one.
4. The refusal message says that **no rate was published for that period**, so the
   currency was not being quoted and the closest preceding rate does not apply. A user
   holding baht should not conclude their download is broken. It also gives the gap's
   ends, and suggests re-downloading only if they expected rates in that period.

## Authority

05 rule 11; Folio S5-F4-C1 ¶1.4; decision 0024. Measurement: Bank of Canada Valet,
`observations/group/FX_RATES_DAILY/json?start_date=2017-01-03` and
`observations/FXUSDCAD/json?start_date=2017-01-03`, downloaded 2026-11-28.
