# Limitations and compatibility

- **Platforms:** Linux amd64 is the verified integration target. macOS/Windows are experimental until smoke-tested.
- **Blender:** Family `5.3` required by `doctor`. Beta builds used in development are not a release LTS claim.
- **Determinism:** Same declaration → byte-identical compile artifacts. Pixel-identical renders across GPUs/OS/versions are **not** promised.
- **Language:** No arbitrary Python, user `.blend` import, physics, rigs, or custom node graphs.
- **Outputs:** Opaque RGB or transparent RGBA (`scene.film_transparent: true`) PNG frames + editable `.blend` + manifest. No FFmpeg/video in v1.
- **Forms & Assets:** Built-in forms (`cube`, `plane`, `cylinder`, `triangular_prism`) and exact-ID catalogue assets (`base_cube`, `column_chart`). No RAG.
- **Fonts:** Bundled DejaVu Sans; see `DejaVuSans.LICENSE`.
