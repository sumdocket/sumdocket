# 0039 — An explicit `rates fetch` command downloads Bank of Canada rates

- Status: accepted (PR #5, owner, 2026-11-29)
- Plan question: none (raised after D6; amends decision 0024 point 1)
- Kind: engine choice (scope of network use)
- Amends: [0024](0024-foreign-exchange-rates.md) point 1

## Decision

1. **The engine still never uses the network.** No package that computes (`engine`,
   `fx`, `journal`, `rulepack`, `ledger`) makes a network call, and `ledger` and `year`
   read rates only from files named with `-rates`.
2. **One CLI command does: `sumdocket rates fetch`.** Run on purpose, it downloads the
   Bank of Canada's daily `FX_RATES_DAILY` group from Valet, from 2017-01-03 (the first
   day of the current daily series) to the latest published day, as JSON. It checks the
   file with the same strict reader as `-rates` (decision 0031) before saving it, prints
   its coverage and SHA-256, and saves it to a file the user then passes with `-rates`.
   A failed or invalid download leaves any existing file untouched.
3. **It fetches the whole group, not chosen currencies or dates.** The request reveals
   nothing about what or when the user traded, and one cached file serves every
   computation, as the Bank asks for daily data.
4. **Reproducibility is unchanged.** A result depends on the rates file's exact bytes,
   identified by its SHA-256 in every translated row (decision 0031). Fetching again
   later gives a newer file with a new hash; published days do not change, and if one
   ever did, merging the two files would be refused (`E.R11.RATE_CONFLICT`).
5. **Paid services.** If Bank of Canada rates reach users through a paid service, its
   terms (section 1.3) require telling prospective buyers that the rates come from the
   Bank's website, where they are free. This applies to the hosted product, not to the
   free CLI.

## Authority

Decisions 0024, 0031; Bank of Canada, Valet API how-to guide (caching daily data) and
Terms of use, sections 1.1 and 1.3 (read 2026-11-28).
