#!/usr/bin/env bash
# Exercise the extracted first-party resource example and its failure controls.
set -euo pipefail
PACKAGE="${1:?extracted package directory required}"
BLENDER_BIN="${2:?Blender executable required}"
CLI="${PACKAGE}/blendctl"
EXAMPLE="${PACKAGE}/examples/resources/blue-panel"
for tool in jq ffmpeg unshare; do command -v "$tool" >/dev/null || { printf 'resource check: missing %s\n' "$tool" >&2; exit 1; }; done
for file in NOTICE.md panel.gltf panel.res.json scene.json; do
  [[ -f "$EXAMPLE/$file" ]] || { printf 'resource check: missing packaged example file %s\n' "$EXAMPLE/$file" >&2; exit 1; }
done

WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT
cp -R "$EXAMPLE" "$WORK/library"
SCENE="$WORK/library/scene.json"
SIDECAR="$WORK/library/panel.res.json"
"$CLI" resdef prepare "$SIDECAR" --plan --json > "$WORK/plan.json"
jq -e '.download_bytes == 0' "$WORK/plan.json"
"$CLI" resdef validate "$SIDECAR" --verify-hashes --json
"$CLI" validate "$SCENE" --json
"$CLI" preview "$SCENE" --blender "$BLENDER_BIN" --frame 1 --out "$WORK/preview" > "$WORK/result.json"
cat "$WORK/result.json"
manifest="$(jq -er .manifest "$WORK/result.json")"
preview="$(jq -er .png "$WORK/result.json")"
saved="$(jq -er .blend "$WORK/result.json")"
jq -e '.status == "complete"' "$manifest"
decode_preview() {
  ffmpeg -nostdin -v error -xerror -i "$1" -f null -
}
decode_preview "$preview"
head -c 24 "$preview" > "$WORK/truncated.png"
if decode_preview "$WORK/truncated.png"; then
  printf 'resource check: decoder accepted a truncated preview\n' >&2; exit 1
fi

mv "$SIDECAR" "$WORK/removed.res.json"
if "$CLI" validate "$SCENE" --json > "$WORK/missing.json"; then
  printf 'resource check: validation accepted a missing sidecar\n' >&2; exit 1
fi
jq -e --arg path "$SIDECAR" '.diagnostics[] | select(.code == "RESDEF_FILE_MISSING" and .source == $path)' "$WORK/missing.json"
mkdir "$WORK/relocated"
cp "$saved" "$WORK/relocated/scene.blend"
rm -r -- "$WORK/library"
test ! -e "$WORK/library"

host_net="$(readlink /proc/self/ns/net)"
unshare --user --map-root-user --net bash -c '
  set -euo pipefail
  host_net=$1
  shift
  [[ "$(readlink /proc/self/ns/net)" != "$host_net" ]]
  awk "NR > 2 && \$1 != \"lo:\" { exit 1 }" /proc/net/dev
  exec "$@"
' bash "$host_net" "$BLENDER_BIN" --background --factory-startup --disable-autoexec "$WORK/relocated/scene.blend" \
  --python-exit-code 1 --python-expr '
import bpy
panel = bpy.data.objects["blue_panel"]
assert panel.type == "MESH" and len(panel.data.vertices) == 4, panel.name
material = panel.data.materials[0]
shader = next(node for node in material.node_tree.nodes if node.type == "BSDF_PRINCIPLED")
color = list(shader.inputs["Base Color"].default_value)
assert all(abs(actual - expected) < 0.0001 for actual, expected in zip(color, [0.025, 0.32, 0.84, 1])), color
print("RESOURCE_REOPEN_OK", panel.name, len(panel.data.vertices), material.name, color)
'
