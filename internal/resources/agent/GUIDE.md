# MoBlend agent guide (v1)

Local-only authoring. There is **no RAG**, embeddings, or remote retrieval. Use exact catalogue asset IDs from `blendctl assets list` or UUIDs from prepared local sidecars.

## Product

Write a JSON scene declaration (or a multi-file project) → `validate` → `preview`/`render`. The Go CLI compiles deterministically and drives Blender.

## Exact commands

```bash
blendctl doctor
blendctl schema
blendctl schema project
blendctl schema module
blendctl schema resdef
blendctl assets list
blendctl assets describe base_cube
blendctl assets describe column_chart
blendctl validate scene.json --json
blendctl compile scene.json --out build/
blendctl preview scene.json --frame 24 --out preview/
blendctl render scene.json --out render/
blendctl inspect project.json
blendctl validate project.json --shot intro
blendctl validate project.json --all-shots
blendctl preview project.json --shot intro --out preview/
blendctl guide
```

Environment: set `MOBLEND_BLENDER` if Blender is not on `PATH`. Supported family: Blender **5.3**.

Set `scene.engine` to `"BLENDER_EEVEE"` to render with EEVEE on a Blender-compatible GPU. Omission selects CPU Cycles. `scene.samples` configures the selected engine in preview and full render. Reopen `scene.blend` to inspect the saved settings and use `manifest.json` and `render_settings.json` to check the settings Blender used. For long renders, set a positive `--timeout` such as `20m`. The default Blender process timeout is five minutes. Render prints the job and durable progress paths on stderr when they are ready. Each recorded frame has its dimensions and SHA-256 verified. The complete manifest is published after the full sequence passes verification.

Use `blendctl render scene.json --resume JOB --timeout 20m` to continue an interrupted sequence. Use the same scene or project shot, pack, Blender build and device. The renderer checks existing frame hashes and decodes before reuse. Missing or invalid frames are rendered again. Resume uses the existing job directory and its lock.

Use `blendctl render edited.json --reuse-from JOB --out render/` to start a fresh job after changing one text object's step-interpolated base color track. The original completed job remains available. Other scene settings and animation tracks must agree. The manifest lists rendered and reused frame IDs, and the progress record identifies each reused frame's source job digest. Use a fresh full render for other kinds of edits.

Use `blendctl export JOB --out MOVIE.mp4` to publish a silent H.264 movie from a complete sequence. Export requires local FFmpeg with libx264 and FFprobe. The export receipt binds the movie to the verified frame inventory.

At every video handoff, including external encodes, measure the project with `blendctl storage MOVIE --project DIR`. Pass `--job JOB` for a native export or `--frames-dir DIR` for known external intermediates. Report the measured roots and storage, then ask whether to keep or prune the intermediates. Load the packaged `skills/moblend-prune/SKILL.md` for the approval workflow. Use `blendctl prune` to preview candidates and apply only the exact plan the user approves.


## Declaration essentials

- Required: `schema_version` (`1.0.0`), `asset_pack_version` (`0.1.0`), `scene`, `camera`, `objects`
- Optional transparent background: set `scene.film_transparent: true` to output RGBA PNGs with transparent background (`alpha = 0` outside geometry, `alpha = 255` on solid geometry) while preserving world lighting. Omit or set `false` for opaque RGB PNGs. See `examples/transparent_disk.json`.
- Units: metres, degrees at JSON boundary, colours `#RRGGBB`
- Object types: `text`, `form` (`cube|plane|cylinder|triangular_prism`), `asset` (`base_cube`, `column_chart`, `block_row`)
- Animation: tracks with `step|linear|ease_in_out` on approved properties
- Optional `scene.world_hdri`: `{"asset_id":"quarry_04_puresky","rotation_deg":90,"strength":0.75}`. Rotation is −360…360° (default 0) around Z. Strength is 0…16 (default 1). The map takes precedence over `world_color` and is packed into the saved Blend. Inspect it with `blendctl assets describe quarry_04_puresky`.
- Optional `groups`: `[{"id":"relay","members":["beam","pin"],"location":[0,2,1]}]`. Each object may belong to one group. Its transforms are local to that pivot. A group can animate `location` and `rotation_euler_deg`. Groups are single level, with an identity rotation and origin position by default.
- `block_row`: use `params` with `count` (1–12, default 5), one `heights` value per block (0–1 m, default 1 each), `width` (0.05–2 m, default 0.4), and `spacing` (0.05–8 m, default 0.6). Spacing is center to center along X. Assign material at object level.
- Limits: 32 objects, 8 groups, 64 animation tracks including group tracks, and 600 frames. `validate --json` reports object, group and track budgets. Selected project shots report their resolved counts, and `--all-shots` includes one budget per shot.
- **Title framing:** for front-facing title cards use text `rotation_euler_deg: [90,0,0]`, camera looking along +Y (e.g. location `[0,-7.5,1]`, rotation `[90,0,0]`, focal ~40). Too-close cameras crop letters. Copy `testdata/compile/title_small.json` as a starting plate.
- **Pedestal:** derive exact contact from `plinth_top_z + 0.5 * product.scale.z` (see worked placement below); pull the camera back so the product and plinth are fully in frame.
- **Charts:** bar heights/`bar_count` bind to Geometry Nodes; mesh tint from `material.base_color` on GN instances may not read as solid colour in preview (known limitation — treat values/count as the structural oracle). Use a straight-on, near-level camera (`z_rot = 0`, pitch `82..88°`) to preserve a common apparent baseline.

## Select and prepare local resources

Use `blendctl resdef index --root path/to/pack.res.json` to discover resources in a single pack context. Each entry includes the effective provider and license and the IDs and paths of the definitions that supplied those values. Query each pack separately if a leaf belongs to several packs. Use `blendctl resdef index path/to/directory` to list loose definitions.

```sh
blendctl resdef prepare path/to/pack.res.json --plan
blendctl resdef prepare path/to/pack.res.json
blendctl resdef validate path/to/pack.res.json --verify-hashes
```

The plan lists payload roles, paths, pinned sizes and hashes, local verification status, total bytes and bytes to download. It makes zero requests and writes zero payloads. Each download needs a pinned `size_bytes`, a `sha256` and a direct HTTPS location. Add file locations to the string map `extras.download_urls`, keyed by the matching `files[].path`. A primary payload or single-file asset can use its definition's own `provenance.download_url`. If a companion is missing, the diagnostic identifies its definition, role and path. Use `--asset-dir DIR` when a definition or payload needs access to another approved root.

Preparation reports the number of HTTPS request attempts and bytes streamed into verification. Retry the same command after an interrupted request. Complete verified files are reused, and an incomplete transfer cannot publish the destination. The plan and preparation preserve definitions and their pins. A destination that refers to a resource definition in the graph fails before downloads begin. Discovery, inspection, validation, compilation and rendering use local data.

For inputs you have deliberately edited, run `blendctl resdef refresh path/to/asset.res.json` to recalculate local sizes and hashes in an existing definition. It preserves UUIDs, ownership metadata, URLs and authored fields. Run it on the definition that lists the modified files. A missing or disallowed payload, including a path that refers to the definition itself, leaves the definition intact. `resdef init` generates a fresh sidecar and UUID.

## Bind prepared local resources

Use `blendctl schema scene`, `blendctl schema module`, `blendctl schema project` and `blendctl schema resdef` to check JSON shape. Use `blendctl resdef inspect path.res.json --json` to find UUIDs, asset types and payload roles. `blendctl resdef validate path.res.json --verify-hashes` verifies the inputs in the prepared library. Scene and project validation checks recorded payload hashes before starting Blender.

- Put a `resources` array in the standalone scene or the project manifest. Paths such as `assets/model.res.json` are relative to that document. For a modular project, declare roots in the manifest and put bindings in the appropriate module or entry.
- Inside a sidecar, `files[].path` is relative to the sidecar itself. For example, `assets/model.res.json` can use `payload/model.glb`. Keep glTF companions at the relative paths the model expects and declare each companion in the sidecar. Pin each file's SHA-256 and size.
- To use a library beside the project, declare paths like `../library/model.res.json` and pass `--asset-dir ../library` to validation, compile and preview/render. Repeat the flag for multiple approved roots. `MOBLEND_ASSET_DIRS` accepts a list of approved directories separated by colons on Linux. Payloads and sidecars must resolve within the project directory or an approved root.
- Object placement uses `"type":"resource"` and `resource_uuid` from a `mesh` or `collection` sidecar. Use a `primary` file with format `blend`, `glb` or `gltf`. For Blender libraries, specify the object or collection and its exact datablock name under `bindings.blender`. An omitted name selects the first available datablock of that type. An explicit missing name fails. For glTF and GLB, provide one standalone mesh object. A hierarchy or multiple imported objects produces an unsupported-model diagnostic.
- Material assignment uses `material_resource_uuid` on a mesh with usable UVs for image maps. A `material` sidecar can supply a `primary` Blender library and named material. A `texture_set` sidecar requires at least one Blender-readable still image such as PNG, JPEG or EXR under `texture_albedo`, `texture_roughness`, `texture_metallic` and `texture_normal`. Use OpenGL normal maps. If an object supplies both material fields, the UUID assignment takes priority.
- A native `plane` measures 2 m × 2 m at unit scale and maps its local XY corners onto a unit-square UV layer. The other native forms, text and bundled objects lack supported mesh UVs for texture sets. Imported meshes must provide an active UV layer. A texture set assignment to an imported mesh with missing UVs fails during Blender setup.
- Keep portable model and material images embedded in the source or list each external companion in the sidecar at the path expected by the source. The rendered Blender file packs the used images. Resource material assignments on repeated mesh placements use object slots, which allow different finishes while keeping the geometry shared.
- Environment lighting uses `scene.world_hdri.resource_uuid` from an `hdri` sidecar with a Blender-readable still image, commonly HDR or EXR. Use the `hdri` file role or fall back to `primary`. Choose exactly one of `resource_uuid` and the bundled map's `asset_id` in `world_hdri`. Rotation and strength work with either source.

Each role used by a binding identifies a single payload. Keep related files under companion roles and pin their paths and hashes. Scene validation checks the role and declared format of a bound file before Blender opens it.

For a scene with a sibling `../library` root, `blendctl validate scene.json` reports `RESDEF_PATH_ESCAPE` when the library has no approval. `blendctl validate scene.json --asset-dir ../library` accepts the approved root and checks its recorded payload digests. Use explicit `blendctl resdef prepare` to fetch missing pinned files over HTTPS.

Keep approved resource directories under trusted local control for the duration of a run. A Blender job reopens the resolved local payload paths after MoBlend checks their digests. In a controlled preview, replacing a verified payload at the same path just before Blender started caused Blender to load the replacement. Use a separate staged library for preview and render if another process can modify the original directory during a run.

This example builds a one-frame scene from three prepared sidecars in a sibling library. Run it from the project directory with jq installed. In this example the library contains a UV-mapped model, an image texture set and an HDR environment. Adjust placement and framing for the selected model.

```bash
library=../library
model="$library/model.res.json"
surface="$library/surface.res.json"
sky="$library/sky.res.json"
for sidecar in "$model" "$surface" "$sky"; do
  blendctl resdef validate "$sidecar" --verify-hashes --asset-dir "$library" || exit
done
jq -n --arg model "$model" --arg surface "$surface" --arg sky "$sky" \
  --arg model_id "$(jq -er .id "$model")" \
  --arg surface_id "$(jq -er .id "$surface")" \
  --arg sky_id "$(jq -er .id "$sky")" '{
    schema_version:"1.0.0", asset_pack_version:"0.1.0",
    resources:[$model,$surface,$sky],
    scene:{frame_start:1,frame_end:1,fps:24,resolution:[640,360],samples:16,
           world_hdri:{resource_uuid:$sky_id,rotation_deg:35,strength:1}},
    camera:{id:"camera",location:[0,-4,1],rotation_euler_deg:[80,0,0],focal_length_mm:45},
    objects:[{id:"model",type:"resource",resource_uuid:$model_id,material_resource_uuid:$surface_id}]
  }' > scene.json
blendctl validate scene.json --asset-dir "$library" --json
blendctl preview scene.json --asset-dir "$library" --frame 1 --out preview/
```

Prepare the library before working offline. Validation, compile and render read the prepared files locally.

## Placement, contact, and framing

All `form` `cube`, `form` `cylinder`, `form` `triangular_prism`, and `asset` `base_cube` objects have **unscaled height `1.0` m centered at their local origin** (`z ∈ [-0.5, +0.5]`). After scaling by `scale: [sx, sy, sz]`, the transformed height is `sz` and the transformed **half-height is `0.5 * sz`**. A `triangular_prism` is upright along Z with two horizontal equilateral triangular caps (circumradius `0.5` m) at `z = -0.5` and `z = +0.5` and three vertical planar quad sides (6 vertices, 9 edges, 5 faces). A `form` `plane` lies flat at `z = location.z`. A `column_chart` places bars along the X axis at `y = location.y` with all bar bases resting at `z = location.z`.

### 1. Product on a plinth (exact contact)

Never guess `location.z`. Compute the plinth top and add the product's transformed half-height:

```text
plinth_top_z     = plinth.location.z + 0.5 * plinth.scale.z
product.location.z = plinth_top_z + 0.5 * product.scale.z
```

Worked example (`docs/reviews/p02-s01/worked_plinth_contact.json`, floor at `z = 0`):
- `plinth` (`form: cylinder`): `scale: [1.4, 1.4, 0.24]` → half-height `0.12`, so `location: [0, 0, 0.12]` puts its bottom on `z = 0` and its top at `z = 0.24`.
- `product` (`asset_id: base_cube`): `scale: [0.64, 0.64, 0.64]` → half-height `0.32`, so `location: [0, 0, 0.56]` (`0.24 + 0.32`).
- Camera: `location: [3.4, -3.4, 2.0]`, `rotation_euler_deg: [68, 0, 45]`, `focal_length_mm: 45`. Inspect the preview to confirm zero gap between product and plinth and full framing with breathing room.

### 2. Blocks of different heights on a shared support plane

When placing multiple blocks (`form: cube` or `asset_id: base_cube`) on a shared floor at `z = floor_z`, each block's center height depends on its own `scale.z`:

```text
block.location.z = floor_z + 0.5 * block.scale.z
```

Worked example (`docs/reviews/p02-s01/worked_shared_baseline.json`, `floor` plane at `z = 0`):
- Left block: `scale: [0.6, 0.6, 1.2]` → `location: [-1.4, 0, 0.6]` (`0 + 0.5 * 1.2`)
- Center block: `scale: [0.6, 0.6, 0.5]` → `location: [0, 0, 0.25]` (`0 + 0.5 * 0.5`)
- Right block: `scale: [0.6, 0.6, 0.85]` → `location: [1.4, 0, 0.425]` (`0 + 0.5 * 0.85`)
- Camera check: keep all blocks at the same `y` (`y = 0`) and frame straight-on (`location: [0, -5.8, 1.15]`, `rotation_euler_deg: [83, 0, 0]`, `focal_length_mm: 50`). In the rendered image, verify that all bottom edges lie on one horizontal line with contact shadows touching each base.

### 3. Chart camera framing and common baseline

To keep bar bases aligned on one apparent horizontal baseline and make heights immediately comparable:
- Keep `rotation_euler_deg` yaw at `0` (`[pitch, 0, 0]`) and use a near-level pitch (`82..88°`, where `90°` is horizontal). Steep downward pitch foreshortens bars and shifts bases visually; oblique yaw breaks horizontal baseline alignment.
- Place the camera centered on the chart's X span and pulled back far enough to leave margin on all sides.
- Light with an off-axis key light and a softer opposite-side fill light so front/top/side faces separate cleanly from the background and from neighboring bars.

Worked example (`docs/reviews/p02-s01/worked_chart_framing.json`):
- `floor` (`form: plane`) at `location: [0, 0, 0]`, `scale: [12, 12, 1]` provides a visible ground reference.
- `chart` (`asset_id: column_chart`) at `location: [0, 0, 0]`, `params: { "bar_count": 5, "bar_width": 0.42, "values": [0.3, 0.85, 0.45, 0.95, 0.6] }`.
- Camera: `location: [0, -6.4, 1.35]`, `rotation_euler_deg: [84, 0, 0]`, `focal_length_mm: 50`.
- Preview check: verify all five bars sit flush on the same horizontal line, gaps between bars are clearly visible, and height order matches `values`.

## Projects and modules (multi-file)

Use when separate agents own different parts of a production. Detection is by `kind`/`project_version`, never by filename.

- **Project manifest** (`kind: project`, `project_version: 1.0.0`): lists `entry`, explicit `modules[{id,path}]`, optional `shots[{id,entry}]`.
- **Entry** (`kind: entry`): owns `schema_version`, `asset_pack_version`, `scene`, `camera`; may declare objects/lights/groups/animation and `imports`.
- **Module** (`kind: module`): objects/lights/groups/animation and `imports` only.
- **Namespaces**: each file has `namespace` (`^[A-Za-z][A-Za-z0-9]*$`). Resolved IDs are `{namespace}__{local}`.
- **Import aliases**: unique within each file; duplicate aliases are errors. The entry camera keeps its bare ID for camera animation.
- **Cross-module refs**: `{alias}:{local_id}` after an explicit import; same-file refs stay bare local IDs. Do not write resolved `namespace__id` strings to bypass imports.
- **Limits**: ≤32 modules, import depth ≤8, ≤256 KiB/file, ≤1 MiB project; resolved scene limits still apply.
- **Ownership**: one agent edits one module file; coordinate only on shared entry/camera and import contracts. Do not invent directory scans or implicit overrides.
- **Inspect** lists modules/imports without resolving the whole graph into a scene.
- **Compile** writes to a fresh `moblend-job-*` directory under `--out` (nested under the selected shot ID) and prints the artifact paths. It emits `source_map.json` and `dependencies.json` beside script/data (not part of compile identity).

Examples: `examples/projects/title_modular/`, `examples/projects/three_shots/`.

## Shots (independent targets)

- Multi-shot projects require `--shot <id>` (or sole-shot default). `--all-shots` validates every shot closure and the entire listed dependency graph.
- Selected shot loads **only** its dependency closure; a broken unselected shot does not block the selected one.
- Preview/render with `--out DIR --shot ID` nests under `DIR/<shot>/` for isolation. Concurrent jobs stay in separate job directories.

## Worked examples

- `examples/title.json` — text title reveal
- `examples/pedestal.json` — form + `base_cube` product
- `examples/chart.json` — `column_chart` with `params.values` (0..1) and `bar_count`
- `examples/transparent_disk.json` — centered red disk on transparent RGBA background (`scene.film_transparent: true`)
- `examples/triangular_prism.json` — editable upright cyan triangular prism (`form: "triangular_prism"`)
- `examples/projects/title_modular/` — modular title paired with flat fixture
- `examples/projects/three_shots/` — intro/product/outro sharing `shared.module.json`

## Common diagnostics

| Code | Meaning | Fix |
|---|---|---|
| `SPEC_DUPLICATE_KEY` | Duplicate JSON key | Remove duplicate |
| `SPEC_UNKNOWN_FIELD` | Extra field | Remove unknown keys |
| `SPEC_SCHEMA_VERSION` | Wrong schema | Use `1.0.0` |
| `CAT_UNKNOWN_ASSET` | Bad `asset_id` | `assets list` |
| `SEM_DUPLICATE_ID` | ID clash | Unique ids across camera/lights/objects/groups |
| `PROJ_CYCLE` / `PROJ_PATH_ESCAPE` | Bad module graph/path | Fix imports; keep paths inside the project root |
| `MOD_DUP_IMPORT_ALIAS` | Alias reused in one file | Give each imported module a distinct alias |
| `MOD_ENTRY_ONLY` | Entry settings in a module | Move scene/camera/version fields to the entry |
| `PROJ_FILE_TYPE` / `LIM_FILE_BYTES` | Nonregular or oversized input | Use a bounded regular JSON file |
| `SHOT_REQUIRED` | Multi-shot, no selection | Pass `--shot` or `--all-shots` |
| `ENV_BLENDER_*` | Doctor/preflight | Install/pin Blender 5.3 |

Machine diagnostics go to stdout with `--json`. Project diagnostics include `source` (relative file). Progress/logs go to stderr.

## Unsupported in v1 (do not invent fallbacks)

- Arbitrary Python / bpy paths / undeclared Blender library loads
- RAG / fuzzy asset search / marketplace downloads
- Physics, rigs, Grease Pencil authoring, custom node graphs
- Audio, multi-shot movie assembly, MCP server, GUI
- Multiple cameras, nested groups, undeclared environment files
- Parameterized module instances, remote imports, incremental build cache

## Repair loop

1. `validate --json` and fix pointers/codes (and `source` for projects)
2. `preview --frame N` and inspect PNG + `scene.blend`
3. Adjust text/colours/layout/params; re-validate
4. `render` for full frame range; check `manifest.json` status `complete`

## Output and snapshot safety

Shot IDs must match `^[A-Za-z][A-Za-z0-9_]*$`. Compile, preview and render allocate unique jobs under the output parent, including when the sole shot is selected by default. An escaping shot-directory symlink is rejected.

Only `manifest.json` with status `complete` establishes rendering success. PNGs or `.blend` alone may be partial artifacts from a failed job; render success requires the exact inclusive expected frame set. Failures retain `manifest.failed.json`. Job directories are retained for diagnosis and editing.

Dependency hashes describe bytes read during load, including the manifest, and never re-read project files after rendering. Coordinate edits before starting jobs: this is a per-file snapshot, not an atomic snapshot across concurrent filesystem edits. The loader follows the containment-checked real path; adversarial directory replacement races remain outside the v1 execution-hygiene guarantee.

Version probes and render jobs share process-group cancellation on tested Linux, private configuration directories, and 64 KiB retained log limits with explicit truncation. Successful preview/frame PNGs are fully decoded and checked against declared dimensions before the completion manifest is written.
