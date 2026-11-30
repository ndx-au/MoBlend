# MoBlend

Declarative motion graphics for Blender, designed to reduce token overhead for coding agents.

You (or an agent) write a small versioned **JSON** scene. **`blendctl`** (Go) validates it, compiles deterministic Blender Python against a **bundled asset pack**, and produces an editable `.blend`, PNG frames, and a completion manifest. No RAG, no hosted model, no separate Python install for users.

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
# Prerequisites: Go 1.25+, Blender 5.3 on PATH (or MOBLEND_BLENDER=/path/to/blender)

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

## Portable authoring skill

[MoBlend authoring](skills/moblend-authoring/SKILL.md) guides an agent through scene/module/shot selection, validation, preview inspection, repair and verified rendering. The installed CLI remains the source of truth for schemas, asset controls and limits.

Copy or link the `skills/moblend-authoring/` directory into your harness's supported skill location. A harness without skill discovery can read its `SKILL.md` directly as task guidance. It uses standard Markdown with `name`/`description` YAML frontmatter and ordinary files, commands and image inspection; no harness-specific API or plugin is required. Configure the MoBlend executable/source checkout separately. Installing the skill does not install Blender or the CLI.

## What v1 does not do

Arbitrary Python/`bpy`, user `.blend` import, RAG/fuzzy search, physics/rigs/custom node graphs, video/FFmpeg, MCP, or a GUI. See `docs/LIMITATIONS.md`.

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
| `AGENTS.md` | Agent execution rules |
| [Product requirements](PRD.md) and [roadmap](ROADMAP.md) | Product intent, qualification gates and issue-backed work |
| `.planning/` | Historical delivery records through the first Linux alpha |
| `.progress/` | Append-only Dot Progress log |

## License notes

Bundled DejaVu Sans: see `internal/resources/fonts/DejaVuSans.LICENSE`. Public release publication still requires owner authorization.

Output safety: `--out` is a parent directory. Compile, preview and render create a fresh `moblend-job-*` directory, nested under the selected shot ID for projects with shots. Compile prints its actual paths. Only a `manifest.json` marked `complete` proves render success; partial PNGs and `.blend` files can remain after a failure. Job artifacts remain until manually removed.

Native packaging and version/maturity policy: [release strategy](docs/RELEASING.md). The package builder uses Go and shell tools, creates archives/checksums, and never publishes automatically.
