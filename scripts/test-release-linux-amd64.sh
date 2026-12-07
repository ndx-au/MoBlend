#!/usr/bin/env bash
# Exercise real package builds and tag/output boundaries in a disposable checkout.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT
mkdir "$WORK/source"
tar --exclude=.git --exclude=dist -C "$ROOT" -cf - . | tar -xf - -C "$WORK/source"
cd "$WORK/source"
git init -q -b main
git config core.hooksPath /dev/null
git add -A
git commit -q -S -m 'Packaging acceptance fixture'
git verify-commit HEAD
SCRIPT="$WORK/source/scripts/release-linux-amd64.sh"
expect_failure() {
  if "$@" > "$WORK/expected-failure.log" 2>&1; then
    printf 'expected failure: %s\n' "$*" >&2; exit 1
  fi
}
# Invalid labels must fail before creating a package, not enter linker/shell syntax.
expect_failure env VERSION='../escape' "$SCRIPT" --out "$WORK/invalid"
expect_failure env VERSION='0.2.0-alpha.01' "$SCRIPT" --out "$WORK/leading-zero"
expect_failure env VERSION='0.2.0-alpha.1' "$SCRIPT" --release --out "$WORK/missing-tag"
tag=v0.2.0-alpha.1
tag_ref="refs/tags/$tag"
git tag -s "$tag" -m 'Packaging acceptance tag'
git verify-tag "$tag"
# Model a lightweight tag by querying the type of the same signed commit.
# The fixture forwards every other Git invocation to the real executable.
mkdir "$WORK/lightweight-bin"
cat > "$WORK/lightweight-bin/git" <<'GIT_WRAPPER'
#!/usr/bin/env bash
set -euo pipefail
if [[ $# == 3 && "$1" == cat-file && "$2" == -t && "$3" == "$FIXTURE_TAG_REF" ]]; then
  exec "$FIXTURE_REAL_GIT" cat-file -t "$FIXTURE_SIGNED_COMMIT"
fi
exec "$FIXTURE_REAL_GIT" "$@"
GIT_WRAPPER
chmod +x "$WORK/lightweight-bin/git"
expect_failure env FIXTURE_REAL_GIT="$(command -v git)" FIXTURE_TAG_REF="$tag_ref" \
  FIXTURE_SIGNED_COMMIT="$(git rev-parse "$tag_ref^{commit}")" PATH="$WORK/lightweight-bin:$PATH" \
  VERSION=0.2.0-alpha.1 "$SCRIPT" --release --out "$WORK/lightweight"
grep -F "missing annotated tag $tag" "$WORK/expected-failure.log"
touch dirty-untracked
expect_failure env VERSION='0.2.0-alpha.1' "$SCRIPT" --release --out "$WORK/dirty"
rm dirty-untracked
VERSION=0.2.0-alpha.1 "$SCRIPT" --release --out "$WORK/release-a"
VERSION=0.2.0-alpha.1 "$SCRIPT" --release --out "$WORK/release-b"
STEM=blendctl_0.2.0-alpha.1_linux_amd64
cmp "$WORK/release-a/$STEM.tar.gz" "$WORK/release-b/$STEM.tar.gz"
expect_failure env VERSION='0.2.0-alpha.1' "$SCRIPT" --release --out "$WORK/release-a"
(cd "$WORK/release-a" && sha256sum -c SHA256SUMS && cat SHA256SUMS)
mkdir "$WORK/extracted"
tar -xzf "$WORK/release-a/$STEM.tar.gz" -C "$WORK/extracted"
PACKAGE="$WORK/extracted/$STEM"
[[ -x "$PACKAGE/blendctl" && -f "$PACKAGE/GUIDE.md" && -f "$PACKAGE/DejaVuSans.NOTICE" ]]
[[ -f "$PACKAGE/docs/RELEASING.md" && -f "$PACKAGE/examples/projects/three_shots/project.json" ]]
[[ -f "$PACKAGE/testdata/compile/title_render_tiny.json" ]]
[[ -f "$PACKAGE/examples/resources/blue-panel/NOTICE.md" ]]
"$PACKAGE/blendctl" resdef validate "$PACKAGE/examples/resources/blue-panel/panel.res.json" --verify-hashes --json
grep -qx 'mode=release' "$PACKAGE/BUILD-INFO.txt"
grep -qx 'dirty=false' "$PACKAGE/BUILD-INFO.txt"
grep -qx 'render_check=not_run' "$PACKAGE/BUILD-INFO.txt"
grep -qx 'blender_tested_build=not_tested' "$PACKAGE/BUILD-INFO.txt"
GO_TOOLCHAIN="$(GOTOOLCHAIN=local go version)"
grep -Fqx "go_toolchain=$GO_TOOLCHAIN" "$PACKAGE/BUILD-INFO.txt"
grep -Eq '^ffmpeg_version=[^[:space:]]+$' "$PACKAGE/BUILD-INFO.txt"
go version "$PACKAGE/blendctl" | grep -Fq "go$(<.go-version)"
"$PACKAGE/blendctl" version | grep -q 'blendctl 0.2.0-alpha.1 schema=1.0.0 pack=0.1.0'
"$PACKAGE/blendctl" validate "$PACKAGE/examples/title.json" --json
# Flip one known byte in disposable copies of both checksummed artifacts.
cp -R "$WORK/release-a" "$WORK/tampered-archive"
printf '\x00' | dd of="$WORK/tampered-archive/$STEM.tar.gz" conv=notrunc status=none
expect_failure bash -c 'cd "$1" && sha256sum -c SHA256SUMS' bash "$WORK/tampered-archive"
grep -F "${STEM}.tar.gz: FAILED" "$WORK/expected-failure.log"
cp -R "$WORK/release-a" "$WORK/tampered-executable"
printf '\x00' | dd of="$WORK/tampered-executable/$STEM/blendctl" conv=notrunc status=none
expect_failure bash -c 'cd "$1" && sha256sum -c SHA256SUMS' bash "$WORK/tampered-executable"
grep -F "${STEM}/blendctl: FAILED" "$WORK/expected-failure.log"
# Tag drift, dirty tracked source, and snapshot identity are independent boundaries.
git commit --allow-empty -q -S -m 'New untagged commit'
expect_failure env VERSION='0.2.0-alpha.1' "$SCRIPT" --release --out "$WORK/tag-drift"
printf '\n' >> docs/LIMITATIONS.md
expect_failure env VERSION='0.2.0-alpha.1' "$SCRIPT" --release --out "$WORK/tracked-dirty"
VERSION=0.2.0-alpha.1 "$SCRIPT" --snapshot --out "$WORK/snapshot"
snapshot_info=("$WORK/snapshot"/blendctl_*/BUILD-INFO.txt)
grep -qx 'mode=snapshot' "${snapshot_info[0]}"
grep -q '^version=0.2.0-alpha.1+git\..*\.dirty$' "${snapshot_info[0]}"
grep -qx 'render_check=not_run' "${snapshot_info[0]}"
grep -qx 'blender_tested_build=not_tested' "${snapshot_info[0]}"
printf 'Packaging acceptance: PASS (real build/extract, reproducibility, checksums, versions, clean/tag/output guards)\n'
