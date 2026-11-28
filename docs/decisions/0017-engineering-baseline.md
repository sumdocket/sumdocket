# 0017 — Engineering baseline

- Status: accepted (PR #1, 2026-11-28)
- Plan questions: Q21, Q22, Q23, Q24
- Kind: engine choice

## Decision

| Topic | Choice |
|---|---|
| Event file format (fixtures and CLI input) | **JSON Lines**, one event per line, strict parsing (unknown fields, duplicate keys and trailing data are errors) |
| SQLite driver | **modernc.org/sqlite** (pure Go, no cgo) |
| Module path | **github.com/sumdocket/sumdocket**, library at the repo root |
| Go version | The **latest stable Go release at T1 time**, declared in `go.mod`; bumped deliberately, never implicitly |

## Rationale

- JSON Lines gives line-level diffs on fixtures and is easy to parse strictly with the
  standard library.
- Pure-Go SQLite keeps builds cross-platform and CI simple, and works with
  `go test -race`.
- With zero or near-zero dependencies there is no reason to support older Go versions.
