#!/usr/bin/env bash
# End-to-end Linux amd64 qualification: packaging harness, fresh-dir quickstart,
# short sequence render, saved scene.blend reopen, and missing-Blender control.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BLENDER_BIN="${BLENDCTL_BLENDER:-$(command -v blender || true)}"

if [[ -z "$BLENDER_BIN" || ! -x "$BLENDER_BIN" ]]; then
  printf 'QUALIFY_FAIL: blender executable not found (BLENDCTL_BLENDER=%q)\n' "${BLENDCTL_BLENDER:-}" >&2
  exit 1
fi

printf '=== Pinned Blender build ===\n'
"$BLENDER_BIN" --version

printf '=== Packaging acceptance harness ===\n'
"$ROOT/scripts/test-release-linux-amd64.sh"

WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT

printf '=== Build and extract snapshot package ===\n'
MOBLEND_BLENDER="$BLENDER_BIN" "$ROOT/scripts/release-linux-amd64.sh" --snapshot --verify-render --out "$WORK/pkg"
TARBALL=("$WORK/pkg"/blendctl_*_linux_amd64.tar.gz)
(cd "$WORK/pkg" && sha256sum -c SHA256SUMS)

mkdir -p "$WORK/fresh"
tar -xzf "${TARBALL[0]}" -C "$WORK/fresh"
PKG_DIR=("$WORK/fresh"/blendctl_*_linux_amd64)

printf '=== Fresh-directory quick start & short sequence render ===\n'
(
  cd "${PKG_DIR[0]}"
  ./blendctl doctor --blender "$BLENDER_BIN" --json
  ./blendctl validate examples/title.json --json
  ./blendctl validate examples/pedestal.json --json
  ./blendctl validate examples/chart.json --json
  ./blendctl render testdata/compile/title_render_tiny.json --blender "$BLENDER_BIN" --out "$WORK/render_out" \
    | tee "$WORK/render-result.json"
)
manifest="$(jq -er .manifest "$WORK/render-result.json")"
version="$(jq -er '.blender.version | ltrimstr("Blender ")' "$manifest")"
hash="$(jq -r '.blender.build_hash // "(build hash unavailable)"' "$manifest")"
grep -Fqx 'render_check=passed' "${PKG_DIR[0]}/BUILD-INFO.txt"
grep -Fqx "blender_tested_build=$version $hash" "${PKG_DIR[0]}/BUILD-INFO.txt"
printf 'Archive Blender verification agrees with the extracted-package render.\n'

BLEND_FILES=("$WORK/render_out"/moblend-job-*/out/scene.blend)
if [[ ! -f "${BLEND_FILES[0]}" ]]; then
  printf 'QUALIFY_FAIL: expected saved scene.blend under %s\n' "$WORK/render_out" >&2
  exit 1
fi

printf '=== Reopen saved scene.blend in Blender ===\n'
"$BLENDER_BIN" --background --factory-startup --disable-autoexec "${BLEND_FILES[0]}" \
  --python-exit-code 1 \
  --python-expr "import bpy; objs=[o.name for o in bpy.data.objects]; assert len(objs) >= 2, objs; print('REOPEN_OK', len(objs), objs)"

printf '=== Packaged resource preview, decode and isolated reopen ===\n'
bash "$ROOT/scripts/check-packaged-resource.sh" "${PKG_DIR[0]}" "$BLENDER_BIN"

printf '=== Missing-Blender negative control ===\n'
if "${PKG_DIR[0]}/blendctl" doctor --blender /nonexistent/blender --json >"$WORK/missing.log" 2>&1; then
  printf 'QUALIFY_FAIL: missing-Blender control unexpectedly passed\n' >&2
  exit 1
fi
if "${PKG_DIR[0]}/blendctl" render "${PKG_DIR[0]}/testdata/compile/title_render_tiny.json" \
    --blender /nonexistent/blender --out "$WORK/missing_render" >"$WORK/missing_render.log" 2>&1; then
  printf 'QUALIFY_FAIL: render accepted a missing explicit Blender\n' >&2
  exit 1
fi
if [[ -n "$(find "$WORK/missing_render" -type f \( -name manifest.json -o -name '*.png' \) -print)" ]]; then
  printf 'QUALIFY_FAIL: missing Blender produced render artifacts\n' >&2
  exit 1
fi
printf 'Missing-Blender control failed as expected.\n'
printf 'Linux qualification: PASS\n'
