# Troubleshooting

Common issues when running `blendctl` and how to resolve them.

## Blender not found or wrong version

**Symptom:** `blendctl doctor` fails or reports an unsupported Blender version.

**Fix:**
- Install Blender `5.3.x` and ensure `blender` is on your `PATH`, **or** point directly to it:
  ```bash
  MOBLEND_BLENDER=/path/to/blender blendctl doctor
  ```

## Validation fails before Blender launches

**Symptom:** `blendctl validate` exits non-zero with a JSON diagnostic (`code`, `pointer`, `source`, `message`).

**Fix:**
- Read the `source` file and JSON `pointer` (e.g., `/objects/0/params/values` or `/animation/0/keys/1/value`).
- Common codes:
  - `SPEC_REQUIRED` / `SPEC_ARRAY_LENGTH`: Missing required field or wrong array length (e.g., `resolution` must be 2 ints; `location`/`scale` must be 3 numbers).
  - `CAT_UNKNOWN_ASSET` / `CAT_PARAM_RANGE` / `CAT_PARAM_LENGTH`: Run `blendctl assets list` and `blendctl assets describe <id>` to check exact IDs and bounds.
  - `SEM_TRACK_PROPERTY` / `SEM_TRACK_TARGET_PROPERTY` / `SEM_KEY_VALUE`: Check that the animated property is supported (`location`, `rotation_euler_deg`, `scale`, `material.base_color`, `material.roughness`), that `material.*` targets an object (not a camera or light), and that every keyframe `value` matches the property's type.
  - `PROJ_SHOT_ON_SCENE`: You passed `--shot` on a standalone scene file instead of a `project.json` manifest.

## Objects floating or clipping in rendered previews

**Symptom:** A cube, cylinder, or triangular prism floats above a pedestal or sinks into the floor.

**Fix:**
- Built-in `cube`, `cylinder`, `triangular_prism`, and `base_cube` all have **unscaled height `1.0` m centered at their local origin** (`z ∈ [-0.5, +0.5]`).
- After scaling by `scale: [sx, sy, sz]`, half-height is `0.5 * sz`. To rest flush on a surface at `z = surface_z`, set `location.z = surface_z + 0.5 * sz`.
- Run `blendctl guide` for worked placement and camera-framing examples.

## Inspecting what `blendctl` actually sent to Blender

Run `blendctl compile <input.json> --out /tmp/debug` and inspect the emitted **Runbook** (`scene_data.json`) to verify normalized defaults, resolved modular IDs (`namespace__id`), and exact animation keyframes.
