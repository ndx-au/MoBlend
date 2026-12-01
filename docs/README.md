# MoBlend Documentation

Welcome to the **MoBlend** documentation. MoBlend is a declarative motion-graphics system for Blender: you write small, versioned JSON declarations, and the **`blendctl`** transpiler validates, compiles them into a deterministic **Runbook** (`scene_data.json`), and renders editable `.blend` scenes and PNG sequences headlessly.

## Start Here

- **[Quickstart](QUICKSTART.md)** — Install prerequisites, run `blendctl doctor`, preview your first scene, and render a sequence.
- **[Examples](../examples/)** — Ready-to-run standalone scenes (`title.json`, `pedestal.json`, `chart.json`, `transparent_disk.json`, `triangular_prism.json`) and multi-shot projects (`projects/three_shots/`, `projects/title_modular/`).
- **[Troubleshooting](TROUBLESHOOTING.md)** — Common Blender, validation, and rendering issues and how to fix them.

## Understand MoBlend

- **[Glossary](GLOSSARY.md)** — Canonical definitions for MoBlend, `blendctl`, Runbook (`scene_data.json`), Resource Definitions (`*.res.json`), Scene Declaration, Project Manifest, Module, Entry, Shot, Base Pack, and more.
- **[Resource Definition Spec](RESDEF-SPEC.md)** — Open `*.res.json` v1.0.0 specification for external meshes, PBR texture sets, HDRIs, and hierarchical asset libraries.
- **[Architecture](ARCHITECTURE.md)** — How authored JSON lowers through Go validation and compilation into a Runbook and runs headlessly in Blender.
- **[Limitations](LIMITATIONS.md)** — Supported platforms, Blender version requirements, determinism guarantees, and explicit v1 non-goals.

## Agent Skills & Guides

If you are wiring MoBlend into a coding agent, see the portable skills under [`skills/`](../skills/):

- **[moblend-authoring](../skills/moblend-authoring/SKILL.md)** — End-to-end authoring, validation, preview, and rendering.
- **[moblend-shot-revision](../skills/moblend-shot-revision/SKILL.md)** — Revising a single shot in a multi-shot project without breaking siblings.
- **[moblend-visual-qa](../skills/moblend-visual-qa/SKILL.md)** — Inspecting rendered frames for placement, framing, alpha, charts, and motion.
- **[moblend-debugging](../skills/moblend-debugging/SKILL.md)** — Triaging `validate --json` diagnostics, inspecting the Runbook, and debugging runner failures.
- **[Embedded Agent Guide](../agent/GUIDE.md)** — The compact reference printed by `blendctl guide`.

## Design, Evaluation & Operations

- **[Declarative Interfaces for LLMs](DECLARATIVE-INTERFACES-FOR-LLMS.md)** — The design thesis and evaluation methodology behind MoBlend.
- **[Test Playbook](TEST-PLAYBOOK.md)** — End-to-end verification playbook and benchmark procedures.
- **[Releasing](RELEASING.md)** — Building, signing, and qualifying Linux amd64 release archives.
