# Limitations and Compatibility

- **Platforms:** Linux amd64 is the qualified integration target. macOS and Windows are experimental until smoke-tested.
- **Blender:** The `5.3` family is required by `blendctl doctor`.
- **Determinism:** Equivalent inputs always compile to a byte-identical **Runbook** (`scene_data.json`) and `apply_scene.py`. Pixel-identical renders across different GPUs, operating systems, or Blender versions are **not** promised.
- **Language:** Declarations are pure data—no arbitrary Python/`bpy`, expressions, user `.blend` imports, physics, rigs, or custom node graphs.
- **Outputs:** Opaque RGB or transparent RGBA (`scene.film_transparent: true`) PNG frames, an editable `scene.blend`, and a `manifest.json` receipt. Optional local FFmpeg export produces silent H.264 MP4 at even dimensions. The movie has no alpha channel. Linux storage and prune commands use filesystem allocation metadata.
- **Forms & Assets:** Built-in forms (`cube`, `plane`, `cylinder`, `triangular_prism`) and exact-ID catalogue assets (`base_cube`, `column_chart`, `block_row`). No fuzzy search or RAG.
- **Animation:** Supports `location`, `rotation_euler_deg`, `scale`, `material.base_color`, and `material.roughness` on objects (and transform properties on cameras/lights) with `step`, `linear`, or `ease_in_out` interpolation. Geometry Nodes parameter animation (`property: "param"`) is not supported in v1.
- **Fonts:** Bundled DejaVu Sans (`DejaVuSans.ttf`); see `DejaVuSans.LICENSE`.
