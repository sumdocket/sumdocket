# Releasing and verifying Sumdocket

How a release is made, how anyone can check that a binary is what it claims to be, and
what happens when a release is wrong. The reasoning behind these steps is in
[plan/release.md](plan/release.md).

## What a release contains

For each version `vX.Y.Z`, the GitHub release has:

- six archives, `sumdocket_vX.Y.Z_<os>_<arch>.tar.gz` (`.zip` for Windows), for `linux`,
  `darwin` and `windows` on `amd64` and `arm64`, each holding the binary, `LICENSE` and
  `README.md`;
- `SHA256SUMS`, the SHA-256 of every archive, headed by the Go toolchain that built them;
- a build provenance attestation for every archive and for `SHA256SUMS`;
- the release notes: that version's section of [CHANGELOG.md](../CHANGELOG.md), whose
  heading is what triggered the release.

The same version can be installed from source with
`go install github.com/sumdocket/sumdocket/cmd/sumdocket@vX.Y.Z`.

## Verifying a release

### Checksums

Download `SHA256SUMS` next to the archive, then:

```sh
sha256sum --ignore-missing -c SHA256SUMS          # Linux
shasum -a 256 sumdocket_vX.Y.Z_darwin_arm64.tar.gz # macOS: compare with the line in SHA256SUMS
```

On Windows, in PowerShell: `Get-FileHash sumdocket_vX.Y.Z_windows_amd64.zip -Algorithm SHA256`,
and compare with the line in `SHA256SUMS`.

### Provenance

With the [GitHub CLI](https://cli.github.com/):

```sh
gh attestation verify sumdocket_vX.Y.Z_linux_amd64.tar.gz --repo sumdocket/sumdocket
```

This confirms the archive was built by this repository's release workflow from the
tagged commit, and has not changed since.

### The version inside the binary

```sh
sumdocket version
```

It prints the version, the full commit with its time (and a marker if the tree had
uncommitted changes), the Go toolchain and platform, and the rule packs the binary
carries. A release binary reports exactly `vX.Y.Z` with no uncommitted changes; the
release workflow refuses to publish one that does not.

### Rebuilding it yourself

Release binaries are built to be reproducible: from the same tag with the same Go
toolchain, a build should be byte-for-byte identical to the release binary, on any
machine. `v0.1.0-rc.2` was rebuilt this way and every archive matched byte for byte.
Use the toolchain named at the top of `SHA256SUMS`:

```sh
git clone --branch vX.Y.Z https://github.com/sumdocket/sumdocket
cd sumdocket
GOTOOLCHAIN=local CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -o sumdocket ./cmd/sumdocket
sha256sum sumdocket   # compare with the binary extracted from the release archive
```

Use the `GOOS` and `GOARCH` of the archive you are checking, and name the output
`sumdocket.exe` for Windows. To check the archives themselves, run
`.github/scripts/release-build.sh vX.Y.Z OUTDIR` from the tagged checkout and compare its
`SHA256SUMS` with the release's.

## Making a release (maintainers)

A release is a merge to master. Nobody pushes a tag by hand.

1. **Check the gates** in [plan/release.md](plan/release.md) §6. For v0.1.0 they include
   a successful release candidate and the Rule 11a confirmation.
2. **Open a pull request that adds the version heading** to `CHANGELOG.md`: rename
   `[Unreleased]` to `[X.Y.Z] - YYYY-MM-DD` (or add `[X.Y.Z-rc.N] - YYYY-MM-DD` for a
   pre-release), start a new empty `[Unreleased]` above it, and list any event-format
   change under **Breaking**. The heading is the decision to release: check the version
   and the gates before merging, because the tag it creates is permanent (see below).
3. **Merge it.** On every push to master the release workflow reads the newest version
   heading in `CHANGELOG.md`. If that version has no tag yet, it:
   1. runs the tests;
   2. tags the commit `vX.Y.Z` locally and builds the six archives with the pinned
      toolchain, checking that each binary reports `vX.Y.Z` with no uncommitted changes;
   3. writes `SHA256SUMS` and attests the archives and `SHA256SUMS`;
   4. only then pushes the tag and publishes the release, with that version's changelog
      section as its notes (a pre-release for `-rc` versions).

   If any step fails, nothing is tagged or published; fix the cause and merge again.
   A push whose newest heading is already tagged releases nothing.
4. **Check the published release:** six archives and `SHA256SUMS` are present; one
   archive passes `gh attestation verify`; its binary's `sumdocket version` is right. Then
   check that `go install github.com/sumdocket/sumdocket/cmd/sumdocket@vX.Y.Z` works.

Published releases are immutable (repository setting): once the workflow publishes a
release, its tag cannot be moved or deleted and its assets cannot be changed. The tag
ruleset also stops anyone but repository admins from moving or deleting a `v*` tag.

### Release candidates so far

- `v0.1.0-rc.1`: tagged by hand before the release workflow existed. The build stopped
  at the version check because the build output inside the checkout marked the tree as
  modified, so nothing was published. The tag stays, as tags always do.
- `v0.1.0-rc.2`: the first run of the release workflow, from a changelog merge. All
  checks passed: six archives, `SHA256SUMS`, attestations, the embedded version, and a
  byte-for-byte rebuild.

## When a release is wrong

Tags are never moved or deleted, and a version is never rebuilt under the same number.
Once the Go module proxy has fetched a version, it keeps it permanently; that includes a
pre-release such as `v0.1.0-rc.1`, even if its GitHub release is deleted.

Instead:

1. Fix the problem and release the next patch version.
2. In that release's `go.mod`, retract the bad version with the reason, for example
   `retract v0.1.1 // wrong ACB for return of capital on foreign funds`. The `go` command
   then steers users away from it.
3. Mark the bad GitHub release's notes with a warning pointing to the fix.
4. Record the error under **Fixed** in the changelog, saying which results it affected.
