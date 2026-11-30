---
name: moblend-debugging
description: Diagnose and repair MoBlend validation errors, Runbook (scene_data.json) compilation issues, and headless Blender runner failures. Use when blendctl validate, compile, preview, render, or doctor fails.
---

# MoBlend Debugging & Diagnostics

Triage `blendctl` failures systematically without guessing schema fields or rewriting unrelated code.

## 1. Check the environment first (`doctor`)

If `preview` or `render` fails before producing frames, run:

```text
blendctl doctor --json
```

Verify Blender `5.3.x` is found. Use `MOBLEND_BLENDER=/path/to/blender` to point to a specific executable.

## 2. Triage `validate --json` diagnostics

`blendctl validate` never launches Blender. Every error includes `code`, `stage`, `pointer`, `source`, and `message`:

| Code prefix | Meaning | Action |
|---|---|---|
| `SPEC_*` | Raw JSON syntax, missing required key, wrong array length, or unknown field | Fix the exact JSON field at `pointer` in `source`. Check `blendctl schema`. |
| `CAT_*` | Unknown `asset_id`, unknown param, bad param type, out-of-range value, or invalid array length (`CAT_PARAM_LENGTH`) | Run `blendctl assets list` and `blendctl assets describe <id>`. |
| `SEM_*` | Semantic error (frame range, duplicate ID, unsupported animation property, `material.*` on camera/light, bad keyframe `value` type) | Fix the target/property/value at `pointer`. |
| `PROJ_*` / `MOD_*` | Project manifest, missing module, cycle, duplicate namespace, or `--shot` used on a standalone scene (`PROJ_SHOT_ON_SCENE`) | Run `blendctl inspect project.json` and check module imports/kinds. |
| `LIM_*` | Resource limit exceeded (resolution, samples, frame span, object/light/track count, file size) | Reduce workload or report the limit honestly; do not silently distort the brief. |

## 3. Inspect the compiled Runbook (`scene_data.json`)

When validation passes but the rendered result is unexpected, compile without launching Blender and inspect the **Runbook**:

```text
blendctl compile <input.json> --out /tmp/debug-runbook [--shot <ID>]
```

Inspect `/tmp/debug-runbook/**/scene_data.json` to verify:
- Normalized defaults (`scale`, `material`, `world_color`, `focal_length_mm`).
- Qualified modular IDs (`<namespace>__<local_id>`) and `source_map.json`.
- Exact animation `target_id`, `property`, `interpolation`, and `keys`.

## 4. Isolate and minimize

If a failure persists after two focused repairs, minimize the declaration to the smallest failing JSON, retain the `stderr`/log output, and report the exact reproduction rather than thrashing.
