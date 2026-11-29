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
- the release notes: that version's section of [CHANGELOG.md](../CHANGELOG.md).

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
machine. The first dry run (`v0.1.0-rc.1`) checks this before it is promised for a
release. Use the toolchain named at the top of `SHA256SUMS`:

```sh
git clone --branch vX.Y.Z https://github.com/sumdocket/sumdocket
cd sumdocket
GOTOOLCHAIN=local CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -o sumdocket ./cmd/sumdocket
sha256sum sumdocket   # compare with the binary extracted from the release archive
```

Compare the binaries, not the archives: the archive also records file times. Use the
`GOOS` and `GOARCH` of the archive you are checking, and name the output `sumdocket.exe`
for Windows.

## Making a release (maintainers)

1. **Check the gates** in [plan/release.md](plan/release.md) §6. For v0.1.0 they include
   the public repository, the dry run, and the Rule 11a confirmation.
2. **Update the changelog** in a pull request: rename `[Unreleased]` to
   `[X.Y.Z] - YYYY-MM-DD`, start a new empty `[Unreleased]`, and list any event-format
   change under **Breaking**. Merge it.
3. **Tag the merged commit on master**, once its CI is green:

   ```sh
   git switch master && git pull
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   ```

   Pushing the tag publishes the Go module, permanently (see below). Check the commit
   before you push.
4. **The release workflow** runs the tests, builds the six archives with the pinned
   toolchain, checks that each binary reports `vX.Y.Z`, writes `SHA256SUMS`, attests the
   archives, and creates a **draft** release.
5. **Review the draft:** six archives and `SHA256SUMS` are present; one archive passes
   `gh attestation verify`; its binary's `sumdocket version` is right; the notes match the
   changelog.
6. **Publish** the draft. Then check that
   `go install github.com/sumdocket/sumdocket/cmd/sumdocket@vX.Y.Z` works.

Pre-releases are tagged `vX.Y.Z-rc.N` and published as GitHub pre-releases.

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
