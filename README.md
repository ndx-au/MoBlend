# MoBlend

Declarative motion graphics for Blender, designed to reduce token overhead for coding agents.

You (or an agent) write a small versioned **JSON** scene or multi-shot project. The **`blendctl`** transpiler (Go) validates it, compiles a deterministic **Runbook** (`scene_data.json`) alongside trusted Blender glue (`apply_scene.py`) against a **bundled asset pack**, and produces an editable `.blend`, PNG frames, and a completion manifest. No RAG, no hosted model, no separate Python install for users.

**Status:** Linux amd64 **alpha**, `v0.2.0-alpha.1` (historical implementation phases 0–8 delivered on Linux; authoring and visual qualification remain open). Blender **5.3** family required. macOS/Windows not verified yet. Multi-file projects and independent shots are supported on top of single-file scenes.

## Why this can reduce token cost

When a model drives Blender through generated Python or sequences of low-level tool calls, it can spend tokens on API setup, context management, repeated implementation code and debugging. MoBlend moves supported implementation work into a reusable compiler and asset pack. The agent authors a compact scene declaration; local software supplies the Blender execution code without another model generation step.

The intended savings come from several parts of the authoring loop:

- **Less generated implementation code:** declare supported objects, properties and animation tracks while the compiler handles their Blender bindings.
- **Focused context:** read the relevant schema, asset controls, modules and shot dependencies as needed.
- **Targeted repairs:** structured validation errors identify the source file and field to fix before a render is attempted.
- **Smaller revisions:** edit an owned module or selected shot while preserving the rest of the production.

These choices aim to reduce total model token usage across authoring and repair, not merely the size of the first response. Guides, schemas, tool feedback and image inspection still contribute to context and cost. In a paired Linux study using Codex CLI and GPT-6.2-Sol at medium reasoning, both workflows delivered all 12 supported briefs. Total tokens were within 0.07% of one another. MoBlend used 761 seconds of authoring time versus 1,032 seconds for direct Blender MCP on that host. [Study results and limits](https://github.com/ndx-au/MoBlend-tests/tree/dc4863e/p01/results)

The same explicit, validated declarations can reduce hidden-state and sequencing errors while making revisions easier to inspect. [Declarative interfaces for LLMs and the design of MoBlend](docs/DECLARATIVE-INTERFACES-FOR-LLMS.md) develops the argument, its limits and how to evaluate it.

## Quick start

```bash
# Prerequisites: Go 1.25.6 or newer, Blender 5.3 on PATH (or MOBLEND_BLENDER=/path/to/blender)

go test ./...
go run ./cmd/blendctl doctor
go run ./cmd/blendctl preview testdata/compile/title_small.json --frame 24 --out /tmp/moblend-out
```

Open `/tmp/moblend-out/moblend-job-*/out/preview.png` and `scene.blend`.

Release binary:

```bash
scripts/release-linux-amd64.sh --snapshot --verify-render
# Use the package path printed by the builder.
```

## CLI

| Command | Purpose |
|---|---|
| `doctor` | Check Blender path/version |
| `guide` | Print the local agent guide |
| `schema [scene\|project\|module]` | Print JSON Schema (scene default) |
| `assets list` / `assets describe <id>` | Exact-ID catalogue |
| `validate <scene-or-project.json> [--json] [--shot ID\|--all-shots]` | Strict parse + semantic checks (no Blender) |
| `compile <scene-or-project.json> --out DIR [--shot ID]` | Emit trusted script + canonical data (no Blender) |
| `inspect <project.json>` | Machine-readable module/shot listing |
| `preview <scene-or-project.json> [--frame N] [--out DIR] [--shot ID]` | One frame + `.blend` + `manifest.json` |
| `render <scene-or-project.json> [--out DIR] [--shot ID]` | Full frame range under `frames/` |
| `smoke` | Pack/runner boundary smoke |

Set `MOBLEND_BLENDER` if Blender is not on `PATH`.

## Examples

| File | Composition |
|---|---|
| `examples/title.json` | Text title reveal |
| `examples/pedestal.json` | Cylinder plinth + `base_cube` product |
| `examples/chart.json` | `column_chart` Geometry Nodes bars |
| `examples/transparent_disk.json` | Red disk with transparent RGBA film (`scene.film_transparent: true`) |
| `examples/triangular_prism.json` | Editable upright cyan triangular prism (`form: "triangular_prism"`) |
| `examples/projects/title_modular/` | Modular title (paired flat fixture under `testdata/project/`) |
| `examples/projects/three_shots/` | Intro/product/outro sharing one module |

Catalogue assets: `base_cube`, `column_chart`. Scene schema `1.0.0`, project/module `1.0.0`, asset pack `0.1.0`.

Agents should start with `blendctl guide` (also `agent/GUIDE.md`). Use exact asset IDs only; repair from `validate --json` diagnostics.

## Documentation

Human-first documentation lives under [`docs/`](docs/README.md):

| Guide | Purpose |
|---|---|
| [Documentation Hub](docs/README.md) | Full index of guides, references, and design docs |
| [Quickstart](docs/QUICKSTART.md) | Prerequisites, `doctor`, preview, render, and multi-shot workflow |
| [Glossary](docs/GLOSSARY.md) | Canonical terms (`blendctl`, Runbook / `scene_data.json`, Shot, Base Pack, etc.) |
| [Architecture](docs/ARCHITECTURE.md) | End-to-end compilation and headless Blender pipeline |
| [Troubleshooting](docs/TROUBLESHOOTING.md) | Common Blender, validation, and placement fixes |
| [Limitations](docs/LIMITATIONS.md) | Supported platforms, Blender 5.3 requirement, and v1 boundaries |

## Agent skills

Portable agent skills under [`skills/`](skills/) separate agent workflows from human docs:

| Skill | Focus |
|---|---|
| [moblend-authoring](skills/moblend-authoring/SKILL.md) | End-to-end scene/project authoring, validation, preview, and rendering |
| [moblend-shot-revision](skills/moblend-shot-revision/SKILL.md) | Revising one shot in an existing multi-shot project while preserving siblings |
| [moblend-visual-qa](skills/moblend-visual-qa/SKILL.md) | Inspecting PNGs for contact, framing, alpha corners, charts, and motion |
| [moblend-prune](skills/moblend-prune/SKILL.md) | Reporting storage and confirming any prune after video delivery |
| [moblend-debugging](skills/moblend-debugging/SKILL.md) | Triaging `validate --json` diagnostics, Runbook (`scene_data.json`), and runner failures |
| [moblend-resource-discovery](skills/moblend-resource-discovery/SKILL.md) | Exploring external asset libraries, generating `*.res.json` resdefs, and referencing assets by UUID |

Copy or link any skill directory under `skills/` into your harness's skill location, or point your agent directly at the `SKILL.md` files. The installed `blendctl` CLI remains the source of truth for schemas, asset controls, and limits (`blendctl guide`).

## What v1 does not do

Arbitrary Python/`bpy`, user `.blend` import, RAG/fuzzy search, physics/rigs/custom node graphs, audio mixing, MCP, or a GUI. See `docs/LIMITATIONS.md`.

## Development

```bash
scripts/check.sh                          # gofmt, vet, unit tests
go test ./internal/runner -count=1        # Blender integration (needs Blender)
scripts/build-base-pack.sh                # regenerate pack base
scripts/build-column-chart.sh             # add/update column chart GN
scripts/make-contact-sheet.sh             # title/pedestal/chart contact sheet
```

Layout: `cmd/blendctl`, `internal/{spec,validate,compile,project,runner,resources}`, embedded pack/fonts/schema under `internal/resources/`.

## Docs and project history

| Doc | Role |
|---|---|
| `docs/QUICKSTART.md` | First render |
| `docs/TROUBLESHOOTING.md` | Common failures |
| [Test playbook](docs/TEST-PLAYBOOK.md) | Scenario battery, authoring prompts and regression repair loop |
| [Playbook run 2026-11-04](docs/TEST-PLAYBOOK-RUN-2026-11-04.md) | Latest recorded A/B/C/D/M/S + P-brief results |
| `docs/LIMITATIONS.md` | Compatibility boundaries |
| [Agent workflow](AGENTS.md) | Agent execution rules |
| [Product requirements](PRD.md) and [roadmap](ROADMAP.md) | Product intent, qualification gates and issue-backed work |
| `.planning/` | Historical delivery records through the first Linux alpha |
| [Progress specification](.progress/README.md) | Append-only Dot Progress log |

## License notes

Bundled DejaVu Sans: see `internal/resources/fonts/DejaVuSans.LICENSE`. Public release publication still requires owner authorization.

Output safety: `--out` is a parent directory. Compile, preview and render create a fresh `moblend-job-*` directory, nested under the selected shot ID for projects with shots. Compile prints its actual paths. Only a `manifest.json` marked `complete` proves render success; partial PNGs and `.blend` files can remain after a failure. Job artifacts remain until manually removed.

Native packaging and version/maturity policy: [release strategy](docs/RELEASING.md). The package builder uses Go and shell tools, creates archives/checksums, and never publishes automatically.

The bundled [dotProgress specification](.progress/README.md) and agent integration come from [ndx-au/dotProgress at 64c6d08](https://github.com/ndx-au/dotProgress/tree/64c6d08) under its [MIT license](.progress/LICENSE).
