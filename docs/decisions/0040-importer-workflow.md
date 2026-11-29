# 0040 — Importers: proposed events, map file, provenance, flags

- Status: accepted (PR #7 owner answers, 2026-11-29)
- Plan questions: slice E Q1, Q4, Q11, Q13 (docs/plan/slice-e-importers.md)
- Kind: engine choice

## Decision

1. **Importers propose; they never append.** An import writes a proposed events file
   (JSON Lines, the format `load` reads) and a plain-text review report. The user
   reviews, edits and then runs `load` (0019 point 3, 04 §7).
2. **Every row ends in exactly one state:** *mapped* (one proposed event), *skipped* (a
   known action with no ACB effect, counted by code in the report) or *flagged* (needs a
   human; listed with its row number and reason). Nothing is silently dropped. An unknown
   header refuses the whole file and writes nothing.
3. **A map file links broker identifiers to journal IDs** (`account <number>: <id>`,
   `security <symbol>: <id>`, and `account <number>: registered`). The importer never
   writes `define_security` or `define_account`: issuer, class, currency and location
   are facts the user states (05 rule 3, Part 7 A). An unknown account or symbol flags
   its rows, and the report ends with the missing map lines ready to paste.
4. **Provenance travels with the event (Q4).** Every event kind accepts an optional
   `source` object: `file` (base name), `sha256` (of the file's bytes) and `row`
   (1-based, header is row 1). It is part of the event, so it enters the hash chain and
   the journal, and every imported number stays traceable to its broker row. It has no
   effect on any calculation. Hand-written events omit it.
5. **Registered accounts (Q11).** Rows in an account mapped `registered` are skipped and
   counted. The engine has no registered tracking in v0.1 (0034 point 1).
6. **Documented-but-unverified mappings (Q1).** A mapping built from open-source
   importers or vendor notes rather than a real export is marked in code with the comment
   `documented, not verified against a real export` and cites its source. A row that uses
   one is mapped, and the review report adds a note naming the source. Verification comes
   later from users' real exports; a mapping is then re-labelled, not re-decided.
7. **No classification from a blank field (Q13).** Where a broker leaves the action
   blank, the importer decides from the other columns only when this record or a broker
   record names that combination; any other blank-action row is flagged.

## Authority

04 §7; 05 rules 3, 6, 7, Part 7 A, C; decisions 0019, 0034.
