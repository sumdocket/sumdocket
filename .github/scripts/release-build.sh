#!/usr/bin/env bash
# Builds a release from a tagged checkout: six archives, SHA256SUMS and the
# release notes, in the output directory (docs/releasing.md). The release
# workflow runs it after tagging the commit locally; run it by hand from the
# repository root of a tagged checkout:
#
#   .github/scripts/release-build.sh vX.Y.Z dist
#
# It refuses to build unless the tag is a release version, the Go toolchain
# is exactly the one go.mod names, and every binary reports exactly the tag
# with no uncommitted changes.
set -euo pipefail

tag=${1:?usage: release-build.sh vX.Y.Z OUTDIR}
out=${2:?usage: release-build.sh vX.Y.Z OUTDIR}
module=github.com/sumdocket/sumdocket
# zip stores file times in local time; pin it so a rebuild matches from any
# timezone.
export TZ=UTC

fail() { echo "release-build: $*" >&2; exit 1; }

[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$ ]] || fail "tag $tag is not vX.Y.Z or vX.Y.Z-rc.N"
version=${tag#v}

want=go$(awk '$1 == "go" { print $2 }' go.mod)
have=$(GOTOOLCHAIN=local go env GOVERSION)
[[ $have == "$want" ]] || fail "toolchain is $have; go.mod names $want"

[[ -z $(git status --porcelain) ]] || fail "the working tree has uncommitted changes"
[[ $(git describe --tags --exact-match HEAD) == "$tag" ]] || fail "HEAD is not tagged $tag"

# Archive timestamps come from the commit, so archives are as repeatable as
# the binaries in them.
epoch=$(git log -1 --format=%ct)
# Everything is staged outside the repository and moved to $out only after
# the last build: a file written inside the checkout mid-run would make the
# next build stamp vcs.modified=true (the v0.1.0-rc.1 dry run failed so).
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
stage=$work/out
mkdir -p "$stage"

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
	goos=${target%/*} goarch=${target#*/}
	name=sumdocket_${tag}_${goos}_${goarch}
	dir=$work/$name
	mkdir -p "$dir"
	bin=sumdocket
	[[ $goos == windows ]] && bin=sumdocket.exe
	GOTOOLCHAIN=local CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch \
		go build -trimpath -o "$dir/$bin" ./cmd/sumdocket

	info=$(go version -m "$dir/$bin")
	grep -qxP "\tmod\t\Q$module\E\t\Q$tag\E\t*" <<<"$info" || fail "$name reports a version other than $tag:"$'\n'"$info"
	grep -qxP '\tbuild\tvcs.modified=false' <<<"$info" || fail "$name was built from a modified tree"

	cp LICENSE README.md "$dir/"
	touch -d "@$epoch" "$dir"/*
	if [[ $goos == windows ]]; then
		(cd "$dir" && zip -q -X "$stage/$name.zip" "$bin" LICENSE README.md)
	else
		tar -C "$dir" --sort=name --mtime="@$epoch" --owner=0 --group=0 --numeric-owner \
			-cf - "$bin" LICENSE README.md | gzip -n >"$stage/$name.tar.gz"
	fi
done

(
	echo "# sumdocket $tag, built with $want from $(git rev-parse HEAD)"
	cd "$stage" && sha256sum sumdocket_*
) >"$work/SHA256SUMS"
mv "$work/SHA256SUMS" "$stage/SHA256SUMS"

# Release notes: the version's CHANGELOG section, which is what triggers a
# release in the first place.
notes=$(awk -v h="## [$version]" 'index($0, h) == 1 { on = 1; next } /^## \[/ { on = 0 } on' CHANGELOG.md)
[[ -n ${notes//[[:space:]]/} ]] || fail "CHANGELOG.md has no [$version] section"
{
	echo "$notes"
	echo
	echo "Built with $want. To verify the archives with \`SHA256SUMS\` and \`gh attestation verify\`, see [Verifying a release](https://github.com/sumdocket/sumdocket/blob/$tag/docs/releasing.md#verifying-a-release)."
} >"$stage/notes.md"

rm -rf "$out"
mv "$stage" "$out"
echo "release-build: $tag built into $out"
