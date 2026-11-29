# Importing broker exports

`sumdocket import` reads a broker export and writes **proposed** events to the file you
name with `-out`, and a review report next to it (for `-out proposed.jsonl`, the report
is `proposed.review.txt`; `proposed.jsonl` is just the name used in these examples, not
a default). Nothing enters your journal until you have checked them and run `load`. It
never replaces an existing file.

- **Flags:** `-format`, `-map` and `-out` are required. `-schema` is required with
  `-format mapped` and refused with `questrade` and `wealthsimple`.

- **Formats:** `questrade` (the `.xlsx` from Reports, "Export to Excel"), `wealthsimple`
  (the activities CSV), and `mapped` for any other broker's CSV, through a schema file
  you write once (see [`importer/mapped`](../importer/mapped)).
- **Map file:** you say which journal account and security each broker account number
  and symbol is, and which accounts are registered (their rows are skipped):

  ```
  account 11112222: A1
  account 33334444: registered
  security XEQT.TO: S1
  ```

  Missing lines are listed in the report, ready to paste.
- **Every row is accounted for:** proposed, skipped (no ACB effect, counted by code) or
  flagged with its row number for you to decide. Each proposed event records its source
  file, SHA-256 and row, so every number traces back to the broker's row.
- **Honest about evidence:** some mappings come from open-source importers and vendor
  notes rather than a real export; rows using them carry a "documented, not verified
  against a real export" note. Anonymized real exports help verify them.
- **T3 slips** are entered as `t3_slip` events (see [the event file format](event-file-format.md)). They
  change no ACB; the year summary checks box 42 against your return-of-capital events and
  reports box 21 on its own Schedule 3 line.

Example:

```sh
sumdocket import -format questrade -map map.txt -out proposed.jsonl Activities.xlsx
# review proposed.jsonl and proposed.review.txt, then:
sumdocket load journal.db proposed.jsonl
```
