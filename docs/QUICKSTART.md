# Quickstart

Get from a fresh checkout (or extracted Linux amd64 package) to a rendered preview and editable `.blend` scene in under two minutes.

## Prerequisites

- **Linux amd64** (qualified target)
- **Blender 5.3.x** on `PATH` (or set `MOBLEND_BLENDER=/path/to/blender`)
- **Go 1.25.6 or newer** (for source builds)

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

Use the installed HDRI for world lighting and inspect its packed image in the editable scene. [HDRI settings and asset notice](HDRI.md)

`blendctl validate scene.json --json` reports how many of the 32 object, 8 group and 64 animation-track slots the resolved declaration uses. Pass `--all-shots` to see each project shot's budget.

Use `groups` to give several objects one editable pivot. A group's members use local transforms, and the group accepts location and rotation animation. Use the `block_row` asset for a bank of 1 to 12 rectangular blocks with an editable material, width, spacing and height per block. Its exact controls are listed by `blendctl assets describe block_row`.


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

## Try a resource placement from the extracted package

Run from the extracted package directory with `jq`, FFmpeg and Blender 5.3 on `PATH`. The included blue panel is an original MoBlend mesh with a self-contained glTF payload. See its [asset notice](../examples/resources/blue-panel/NOTICE.md).

```bash
work=$(mktemp -d)
cp -R examples/resources/blue-panel "$work/library"
./blendctl resdef prepare "$work/library/panel.res.json" --plan --json
./blendctl resdef validate "$work/library/panel.res.json" --verify-hashes --json
./blendctl validate "$work/library/scene.json" --json
./blendctl preview "$work/library/scene.json" --frame 1 --out "$work/preview" > "$work/result.json"
jq -e '.status == "complete"' "$(jq -er .manifest "$work/result.json")"
ffmpeg -nostdin -v error -xerror -i "$(jq -er .png "$work/result.json")" -f null -
mkdir "$work/relocated"
cp "$(jq -er .blend "$work/result.json")" "$work/relocated/scene.blend"
mv "$work/library" "$work/moved-library"
blender --background --disable-autoexec "$work/relocated/scene.blend"
```

The plan reports zero bytes to download. Open the rendered image at the returned path and inspect `blue_panel` in the relocated Blender scene. It is a blue mesh with four editable vertices. The saved scene keeps that mesh and its material after the resource library moves.

## Continue a sequence or reuse an unchanged segment

`blendctl render` writes the job and progress paths to stderr. In the job’s
`out/sequence_progress.json`, each frame entry records a fully decoded PNG with
the requested dimensions and its SHA-256. The result JSON and completion
manifest describe the full output after verification. Set a positive Blender
process timeout using Go duration units, such as `30s` or `20m`. The default
is five minutes. A timeout or interruption exits nonzero and leaves recorded
frames available.

```bash
blendctl render scene.json --out render/ --timeout 20m
blendctl render scene.json --resume render/moblend-job-123 --timeout 20m
blendctl render edited.json --reuse-from render/moblend-job-123 --out render/
```

For a project, pass the original `--shot` when selecting its job to resume.
Resume requires the same inputs, asset bundle, Blender executable/build and
effective device settings. It decodes and checks the hash of each recorded
frame. A competing command receives a lock error. Jobs created before progress
tracking need a fresh render.

To reuse frames from an earlier job, start with a completed sequence and edit
one text object's `material.base_color` step track. Shared settings, scene
structure and all other tracks must match. The renderer reuses frames whose
evaluated color is unchanged, copies them into a fresh job and renders every
affected frame. A mismatched dependency or unsupported edit produces a
diagnostic. Even for a supported edit, use the same renderer and host. The
manifest reports the frame IDs rendered and reused on that run.

## 7. Deliver a video and review intermediate storage

Use the `job_dir` from a completed render. Install FFmpeg with libx264 and
FFprobe locally for export. Choose an existing destination directory and a new
filename. H.264 delivery uses even width and height and produces silent video
with no alpha channel.

```bash
blendctl export "$job" --out "$project/screenings/title.mp4"
blendctl storage "$project/screenings/title.mp4" --project "$project" --job "$job"
blendctl prune "$project/screenings/title.mp4" --project "$project" --job "$job" > "$plan"
```

Export verifies the frames, encoded stream and decoded frame count before it
publishes the movie with its `.moblend-export.json` receipt. If an export stops
before publication, a receipt may exist alone. Retry with the same path and
encoder to finish an identical export, or choose a new destination. An existing
movie and matching receipt are returned as delivered. Other existing
destinations are preserved.

On Linux, storage counts allocated filesystem blocks across the project and
optional `--output DIR` roots. It counts each inode once and reports exclusions.
For an external movie, use `--frames-dir DIR` when the intermediates are known.
Where the CLI cannot verify ownership, it reports size without crediting a
frame for pruning.

Keep frames to enable later segment edits. The prune command above only lists
candidates. To apply the reviewed list, pass that plan and its
`approval_sha256` to `blendctl prune --apply "$plan" --approve "$sha"`.
The apply report lists removed, retained and already absent paths, along with
the remaining allocation and frame availability. A retry uses the same list.
Resume rendering to restore missing frames before a fresh export.
