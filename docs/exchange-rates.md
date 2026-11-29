# Bank of Canada exchange rates

Amounts in a foreign currency are translated at the Bank of Canada's daily rate for their
own date (the trade date for trades, the payment date for distributions), or the closest
earlier day the Bank published one. The engine reads rates only from files you pass with
`-rates`; it never goes online itself.

- **`sumdocket rates fetch`** downloads the Bank's daily rates for every currency, from
  2017-01-03 to the latest business day, checks the file, and saves it as
  `boc-fx-rates.json` (use `-out` to choose another name). It prints the file's SHA-256,
  which every translated row also records, so a result can always be traced to the exact
  rates behind it.
- **Or download it yourself** from the Bank's Valet API:
  `https://www.bankofcanada.ca/valet/observations/group/FX_RATES_DAILY/json?start_date=2017-01-03`
  (JSON only, oldest first).
- The Bank publishes each business day by 16:30 ET. A trade dated after the file's last
  day is refused until you fetch again.
- The closest earlier rate is used only across an ordinary gap (a weekend or holiday): the
  next published rate must come no more than 10 calendar days after the one before it. A
  date inside a longer gap, such as a period when the Bank was not quoting that currency,
  is refused (`E.R11.RATE_GAP`, decision 0032).

Rates source: Bank of Canada, used under its [terms of use](https://www.bankofcanada.ca/terms/).
The Bank does not endorse this project.

Example:

```sh
sumdocket rates fetch
sumdocket ledger -as-of 2025-12-31 -rates boc-fx-rates.json journal.db
```
