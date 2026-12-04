# Release mechanics

Status: **approved with flags** (owner review in chat, 2026-11-29); the flags are folded
in below. **Amended the same day (owner decision): releases are changelog-driven.** A
merge to master that adds a new version heading to `CHANGELOG.md` tags, builds, attests
and publishes the release automatically; no tag is pushed by hand and no draft is
reviewed first. The workflow tags only after every check passes. `docs/releasing.md` has
the current steps; the sections below are kept as approved, with this amendment
overriding §3's tag trigger and draft step. How Sumdocket versions, builds, verifies and publishes releases, and what gates
the first one.

## 1. Versioning

- Semantic versioning from `v0.1.0`. Before 1.0 a minor version (v0.2) may change the
  event-file format; a patch only fixes bugs.
- Annotated tags on master, only after CI is green there.
- The tag publishes the Go module: `go install
  github.com/sumdocket/sumdocket/cmd/sumdocket@v0.1.0` and pkg.go.dev work from it.
- **The module proxy is permanent.** Once proxy.golang.org has fetched a version it cannot
  be changed or deleted. A bad release is withdrawn with a `retract` directive in a later
  version, never by moving or re-pushing a tag.

## 2. `sumdocket version` (PR A)

Prints the version, commit, commit time, a `+dirty` marker for an unclean tree, the Go
toolchain, and the rule packs the binary carries: tax years 2025 and 2026, with the
Schedule 3 line mapping verified for 2025 only. Users can see exactly which rules their
binary applies.

It reads `runtime/debug.BuildInfo`; no `-ldflags` injection:

- `go install ...@vX.Y.Z` records the module version.
- `go build` in a checkout records it too since Go 1.24: the version comes from the local
  tag, or a pseudo-version without one, with `+dirty` for uncommitted changes. Verified
  with Go 1.27.4: `go build -trimpath` on a tagged clone reported the tag and kept
  `vcs.revision`, `vcs.time` and `vcs.modified`; `-trimpath` strips file paths, not VCS
  stamping.
- **Fallback (owner flag 1):** if the version is `(devel)` or empty (a build with
  `-buildvcs=false`, or outside a repository), the command prints the `vcs.revision`
  instead, or says that neither is known.
- **The release workflow depends on the tag being present locally.** `actions/checkout`
  fetches one commit and no tags by default, so the workflow checks out with full
  history and tags, and **fails the release** unless `go version -m` on each built
  binary reports exactly the tag being released and `vcs.modified=false`.

## 3. Binaries (PR C: the release workflow)

- Triggered by pushing a `v*` tag; runs the full test suite first.
- Six targets: `linux`, `darwin` and `windows`, each on `amd64` and `arm64`. The SQLite
  driver is pure Go, so `CGO_ENABLED=0 go build` cross-compiles all six with no other
  tooling.
- Built with `-trimpath` from a clean checkout of the tag.
- **Toolchain pinned (owner flag 2):** identical bytes need the identical Go toolchain.
  The workflow installs exactly the version in `go.mod`'s `go` line (`1.27.4` today) and
  sets `GOTOOLCHAIN=local` so nothing switches it silently. The release notes and
  `SHA256SUMS` header name that toolchain.
- Archives: `.tar.gz` (`.zip` on Windows) holding the binary, `LICENSE` and `README.md`.
- `SHA256SUMS` covering every archive.
- GitHub artifact attestations (build provenance), verifiable with `gh attestation
  verify`. On GitHub's current plans they work only in public repositories, so they start
  with the first release after the repository is public.
- No GoReleaser: GitHub's own actions plus the `gh` CLI.
- **The release is created as a draft;** the owner reviews and publishes it by hand.
- PR C adds a new file in `.github/workflows`. The owner has given explicit approval to
  add it; it is reviewed as a PR before merge like any other change.

## 4. Changelog and maintainer docs (PR B)

- `CHANGELOG.md` in the Keep a Changelog format, written by hand; each release's notes
  are its section. Event-format changes always go under **Breaking**: they stop older
  journals from loading.
- `docs/releasing.md`: the maintainer checklist; how users verify checksums,
  attestations and reproducibility (rebuild from the tag with the named toolchain and
  compare SHA-256); and the policy for a bad release (retract, never re-tag).

## 5. Deferred past v0.1

macOS notarization (needs an Apple Developer account, US$99/year; until then the README
points Mac users to `go install` or clearing the quarantine attribute), Windows code
signing, Homebrew and Scoop.

## 6. Order and gates

The steps are ordered, but each one waits on its own gates; none follows the previous
one mechanically.

1. **PR A**: `sumdocket version`. No gate.
2. **PR B**: `CHANGELOG.md` and `docs/releasing.md`. No gate.
3. **PR C**: the release workflow. Owner review of the PR.
4. **Going public** (gates the dry run, owner flag 4):
   - commit-trailer decision: **decided** 2026-11-29, keep the existing trailers, no
     history rewrite;
   - the docs sweep (the 00 Index 404, the Q1 doc, the competitive landscape, the launch
     playbook, the broker-connect doc) and the README refresh (PR #11, on hold);
   - DCO enforcement (the DCO GitHub app) and branch protection on master;
   - stale branches deleted.
5. **Dry run: `v0.1.0-rc.1`**, after the repository is public. Check the draft release,
   the six archives, `SHA256SUMS`, the attestation and `sumdocket version`; then delete
   the draft. **That tag stays in the Go module proxy permanently (owner flag 3)**, even
   after the draft is deleted. It is acceptable because it is a clearly marked
   pre-release and can be retracted, but it is published the moment it is pushed.
6. **`v0.1.0`**, only when all of these hold:
   - the dry run passed;
   - a tax specialist has confirmed Rule 11a (decision 0043);
     **waived by the owner on 2026-12-05**: v0.1.0 was released with Rule 11a still
     marked pending, and any correction follows as a patch release;
   - the README refresh is merged;
   - `CHANGELOG.md` has the v0.1.0 section.

   Verifying the importer mappings against a real broker export is wanted but does not
   block the tag: those rows already carry their "documented, not verified" note.
