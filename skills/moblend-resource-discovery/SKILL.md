---
name: moblend-resource-discovery
description: Explore external 3D asset, mesh, texture, and HDRI libraries, download assets cleanly into a project or shared library, generate and validate universal Resource Definition (*.res.json) files, and reference them by UUID in MoBlend scenes.
---

# MoBlend Resource Discovery & Resdef Authoring

Turn a user's request for external assets (e.g., *"incorporate shrubs from ArchViz library X"* or *"use a studio brick PBR material"*) into a clean, verified, relocatable `*.res.json` resource library that `blendctl` can marshal deterministically.

## 1. Check what is already indexed locally

Before browsing or downloading anything, index existing local resources:

```text
blendctl resdef index ./assets --json
```

Inspect the returned `id` (UUID), `name`, `category`, `tags`, `dimensions_m`, `origin`, `license`, and `agent_notes`. Reuse an existing asset if it satisfies the brief.

## 2. Download and organize new assets cleanly

When fetching from an external catalog (e.g., Poly Haven, ambientCG, Fab, or a studio library):
- Place each leaf asset in its own self-contained folder (e.g., `assets/<provider>/<category>/<slug>/`) so `files[].path` stays relative to the `.res.json` file.
- Verify the license (SPDX identifier, attribution requirement, commercial terms) and record the exact `source_url`, `download_url`, `copyright_owner`, and `pricing`.
- Never execute untrusted scripts from downloaded archives; `blendctl` always runs Blender with `--disable-autoexec`.

## 3. Generate and enrich the `*.res.json` sidecar

Scaffold the sidecar with UUID, SHA-256, and (for `.blend` files) auto-probed `spatial` dimensions and datablock bindings:

```text
blendctl resdef init assets/archviz/shrubs/boxwood_01/boxwood_01.blend
```

Enrich the generated `.res.json` with:
- `summary`, `category`, `tags`, `version`
- `provenance` (`provider`, `provider_asset_id`, `source_url`, `download_url`, `copyright_owner`, `authors`, `license`, `pricing`)
- `agent_notes` (pivot/contact notes, recommended scale range, lighting caveats)
- Additional `files` entries (e.g., `texture_albedo`, `texture_roughness`, `texture_metallic`, `texture_normal`, `thumbnail`) with resdef-relative paths and SHA-256 hashes.

## 4. Organize trunk / branch / leaf collections (optional)

For multi-asset libraries, group leaf `*.res.json` files into `kind: "collection"` (branch) and `kind: "pack"` (trunk) `.res.json` files using `children: [{ "uuid": "...", "path": "..." }]`. Put shared `provenance` defaults on the `pack` so child assets inherit them automatically. Never create self-references or cycles.

## 5. Validate integrity before authoring scenes

```text
blendctl resdef validate assets/library.res.json --verify-hashes --json
```

Confirm zero errors (`RESDEF_CYCLE`, `RESDEF_SHA256_MISMATCH`, `RESDEF_PATH_ESCAPE`, `RESDEF_DUP_UUID`).

## 6. Reference by UUID in MoBlend scenes or projects

1. Add the root `.res.json` path to `resources: ["assets/library.res.json"]` in `scene.json` or `project.json`.
2. Place meshes/collections with `"type": "resource", "resource_uuid": "<uuid>"`, apply PBR texture sets with `"material_resource_uuid": "<uuid>"`, or use external HDRIs with `"world_hdri": { "resource_uuid": "<uuid>" }`.
3. Use `spatial.dimensions_m` and `spatial.origin` from `blendctl resdef index` to place assets flush on floors/pedestals without guesswork.
4. For shared external libraries outside the project directory, pass `--asset-dir /path/to/library` or set `MOBLEND_ASSET_DIRS`.
