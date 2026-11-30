---
name: moblend-visual-qa
description: Visually inspect rendered MoBlend PNG frames and editable scenes for placement/contact, camera framing, transparent alpha corners, chart legibility, and animation motion. Use after blendctl preview or render.
---

# MoBlend Visual QA

A zero exit code from `blendctl preview` or `blendctl render` does **not** prove visual correctness. Always inspect the actual emitted PNGs before accepting or handing off a composition.

## 1. Placement and contact check

Built-in `cube`, `cylinder`, `triangular_prism`, and `base_cube` all have unscaled height `1.0` m centered at their local origin (`z ∈ [-0.5, +0.5]`).
- For a surface at `z = surface_z`, an object with `scale: [sx, sy, sz]` rests flush when `location.z = surface_z + 0.5 * sz`.
- Check for floating gaps (shadow detached under base) or interpenetration (base clipped into floor/pedestal).
- If an object scales over time, animate `location.z` in lockstep so its base stays flush on the surface.

## 2. Framing, clipping, and legibility

- Verify all text is crisp, centered as intended, and never clipped at the top, bottom, or side edges of the viewport.
- Verify hero objects and pedestals sit cleanly inside the frame with balanced margins.
- For `column_chart`, verify every bar is visible, colored as declared, and its relative height can be ranked by eye.

## 3. Transparent film (`scene.film_transparent: true`)

- Confirm the PNG is RGBA (`color_mode = RGBA`).
- Confirm all four image corners have `alpha = 0` (transparent) while solid foreground geometry has `alpha = 255`.
- When visually reviewing, composite over a neutral gray or checkerboard background so transparent edges are clearly visible.

## 4. Animation and multi-frame verification

- Never judge an animation from a single frame. Inspect at least **start**, **midpoint**, and **end** frames (e.g., frames 1, 12, 24).
- For 360° loops (where frame 1 and frame 24 look identical), verify the midpoint frame (frame 12) clearly shows the rotated pose.

## 5. Editable `.blend` handoff check

Confirm `scene.blend` and `manifest.json` exist alongside the rendered PNGs and that `scene.blend` reopens cleanly in Blender.
