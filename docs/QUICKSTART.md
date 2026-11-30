# Quickstart

Get from a fresh checkout (or extracted Linux amd64 package) to a rendered preview and editable `.blend` scene in under two minutes.

## Prerequisites

- **Linux amd64** (qualified target)
- **Blender 5.3.x** on `PATH` (or set `MOBLEND_BLENDER=/path/to/blender`)
- **Go 1.25+** (only if running from source; not needed for packaged `blendctl` binaries)

## 1. Check your Blender environment

```bash
blendctl doctor
# Or from a source checkout:
go run ./cmd/blendctl doctor
```

`doctor` confirms Blender's executable path and verifies it is in the supported `5.3` family.

## 2. Validate a scene (no Blender launched)

```bash
blendctl validate examples/title.json --json
```

Validation checks the JSON schema, asset catalogue parameters, and animation keyframe types in milliseconds without starting Blender.

## 3. Compile a Runbook (`scene_data.json`)

```bash
blendctl compile examples/title.json --out /tmp/moblend-compile
```

This emits the deterministic **Runbook** (`scene_data.json`) and trusted glue (`apply_scene.py`) so you can inspect exactly what Blender will execute.

## 4. Render a single-frame preview

```bash
blendctl preview examples/title.json --frame 24 --out /tmp/moblend-preview
```

Open the emitted `preview.png` and editable `scene.blend` inside `/tmp/moblend-preview/moblend-job-*/out/`.

Try the other packaged examples too:
- `examples/pedestal.json` — product pedestal with `base_cube`
- `examples/chart.json` — colored `column_chart` Geometry Nodes bars
- `examples/transparent_disk.json` — RGBA transparent background (`scene.film_transparent: true`)
- `examples/triangular_prism.json` — editable upright `triangular_prism`

Set `scene.engine` to `"BLENDER_EEVEE"` for EEVEE with a Blender-compatible GPU. Omission selects CPU Cycles. `scene.samples` configures the selected engine. The editable scene retains these settings, and the completion manifest and its `render_settings.json` report the values Blender used.


## 5. Render a full PNG sequence

Use `--blender /path/to/blender` to select the executable for doctor, preview or render. For longer renders use `--timeout 20m` or another positive duration. The default process timeout is five minutes.

```bash
blendctl render examples/title.json --out /tmp/moblend-render
```

Frames are written to `frames/frame_0001.png` … `frame_NNNN.png` alongside `scene.blend` and `manifest.json`.

## 6. Work with a multi-shot project

```bash
blendctl inspect examples/projects/three_shots/project.json
blendctl validate examples/projects/three_shots/project.json --all-shots --json
blendctl preview examples/projects/three_shots/project.json --shot intro --frame 1 --out /tmp/moblend-shot
```

For definitions of all terms, see the [Glossary](GLOSSARY.md).
