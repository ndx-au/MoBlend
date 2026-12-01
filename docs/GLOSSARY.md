# MoBlend Glossary

Canonical terminology for the MoBlend system, its `blendctl` transpiler, and its file formats.

## Core System

- **MoBlend**: The complete declarative motion-graphics system—versioned JSON schemas, bundled first-party asset pack, `blendctl` CLI, documentation, and portable agent skills.
- **`blendctl`**: The Go transpiler and headless Blender runner CLI (`cmd/blendctl`). `blendctl` validates declarations, resolves modular projects, emits deterministic Runbooks, and orchestrates Blender subprocesses.
- **Base Pack (`base.blend`)**: The embedded first-party Blender `.blend` library (`internal/resources/pack/base.blend`) containing vetted meshes and Geometry Nodes groups (e.g., `MoBlend_BaseCube`, `MoBlend_ColumnChart`). Every render starts from a fresh copy of the Base Pack.
- **Asset Catalogue (`catalogue/v1.json`)**: The embedded exact-ID registry (`blendctl assets list`) that declares every supported asset, its parameters, value bounds, and animatable properties.

## Authored Inputs

- **Scene Declaration (`*.json`)**: A standalone JSON file (`schema_version: "1.0.0"`) describing a single scene: timing/resolution (`scene`), `camera`, `lights`, `objects`, and `animation`.
- **Project Manifest (`project.json`)**: A multi-file project index (`kind: "project"`) listing local `modules` and optional `shots`.
- **Module (`*.module.json`)**: A reusable, namespaced scene fragment (`kind: "module"`) containing shared `objects`, `lights`, or `animation`. Modules cannot declare `scene` or `camera`.
- **Entry (`*.entry.json`)**: A top-level module (`kind: "entry"`) that imports shared modules and supplies `scene`, `camera`, `schema_version`, and `asset_pack_version`.
- **Shot**: An independently selectable entry point declared in `project.json` and targeted via `--shot <ID>` across `validate`, `compile`, `preview`, and `render`.
- **Resource Definition (`*.res.json`, resdef)**: A universal, extensible JSON metadata file describing an external asset (leaf), collection (branch), or library pack (trunk) with a canonical UUID, resdef-relative file paths, SHA-256 hashes, spatial bounds, provenance/licensing, and Blender bindings. See [RESDEF-SPEC.md](RESDEF-SPEC.md).

## Intermediate & Output Artifacts

- **Runbook (`scene_data.json`)**: The canonical, key-sorted, normalized intermediate JSON payload emitted by `blendctl compile` and consumed by `apply_scene.py` inside Blender. Equivalent authored inputs (including reordered imports or whitespace differences) always lower to a byte-identical Runbook.
- **Trusted Apply Script (`apply_scene.py`)**: The embedded Blender Python glue script emitted alongside the Runbook. It reads `scene_data.json` as data—never evaluating user strings as code—and builds the Blender scene from the Base Pack.
- **Source Map (`source_map.json`)**: A provenance table emitted for modular projects mapping every qualified object/light ID (e.g., `shared__pedestal`) back to its owning module file.
- **Dependency Manifest (`dependencies.json`)**: A list of all project files and their SHA-256 digests captured during a modular load snapshot.
- **Completion Manifest (`manifest.json`)**: The output receipt written by `blendctl preview` or `blendctl render` recording the generated `scene.blend`, rendered PNG paths, and job status.
