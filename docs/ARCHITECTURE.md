# MoBlend Architecture

MoBlend separates **authoring** (small, versioned JSON declarations) from **execution** (deterministic Go compilation + headless Blender rendering).

## Pipeline Overview

```mermaid
flowchart LR
    Src["Scene Declaration or Project/Modules"] --> Val["spec + validate (Go)"]
    Val --> Comp["compile (Go)"]
    Comp --> RB["Runbook (scene_data.json) + apply_scene.py"]
    RB --> Run["runner (Go subprocess)"]
    Pack["Base Pack (base.blend) + DejaVuSans.ttf"] --> Run
    Run --> Bl["Blender 5.3 (headless)"]
    Bl --> Out["scene.blend + PNGs + manifest.json"]
```

1. **Parse & Validate (`internal/spec`, `internal/validate`)**: Raw JSON is checked for required keys and exact array lengths before Go decoding can supply zero values or truncate arrays. Semantic rules then verify versions, bounds, IDs, catalogue parameters, and animation keyframe value types—failing fast with field-level JSON Pointer diagnostics before Blender ever launches.
2. **Resolve Modular Projects (`internal/project`)**: For `project.json` inputs, `blendctl` loads the selected shot's import closure with bounded file reads, symlink/path-escape containment, cycle/depth checks, and underscore-free namespace qualification (`<namespace>__<local_id>`). Modules are assembled in sorted ID order so import order never affects output.
3. **Compile to Runbook (`internal/compile`)**: The normalized declaration is marshaled with sorted keys into a byte-stable **Runbook** (`scene_data.json`) alongside the embedded **Trusted Apply Script** (`apply_scene.py`). No paths, timestamps, or run IDs enter the Runbook.
4. **Execute in Blender (`internal/runner`)**: `blendctl` extracts the embedded Base Pack (`base.blend`) and font (`DejaVuSans.ttf`) into an isolated job directory and spawns headless Blender via an explicit argument vector (`--background --factory-startup --disable-autoexec`). Process groups and timeouts ensure clean descendant termination.
5. **Verify & Emit Outputs**: `apply_scene.py` builds the scene using Blender's data API, saves an editable `scene.blend`, renders either a single preview PNG or the full PNG frame sequence (opaque RGB or transparent RGBA when `scene.film_transparent: true`), verifies PNG headers/dimensions, and writes `manifest.json`.

## Package Map

| Package | Responsibility |
|---|---|
| `cmd/blendctl` | CLI entry point, subcommands, flag parsing, exit codes, signal handling |
| `internal/spec` | Go declaration types and pre-decode raw JSON structural checks |
| `internal/validate` | Semantic validation, catalogue parameter checks, normalization |
| `internal/project` | Multi-file project manifest, module resolution, shot selection, provenance |
| `internal/compile` | Deterministic Runbook (`scene_data.json`) and `apply_scene.py` emission |
| `internal/runner` | Blender discovery (`doctor`), isolated subprocess execution, timeout/signal cleanup |
| `internal/resources` | Embedded schemas, asset catalogue, `base.blend`, font, `apply_scene.py`, `GUIDE.md` |
| `internal/diag` | Structured diagnostic codes, JSON Pointers, source attribution |

## Key Invariants

- **Declarations are data**: No raw Python, expressions, shell commands, or arbitrary `bpy` paths in JSON.
- **Deterministic Runbooks**: Equivalent inputs compile to byte-identical `scene_data.json` and `apply_scene.py`.
- **Fail before Blender**: Invalid schemas, unknown assets, out-of-range params, and bad animation values fail in Go with zero Blender launches.
- **Clean-room jobs**: Every preview/render starts from the pristine embedded Base Pack in a fresh Blender process.
