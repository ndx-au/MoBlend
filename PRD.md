# MoBlend product requirements

A motion designer or their coding agent can turn a brief into a repeatable, editable Blender composition. The author writes local JSON, receives field-level diagnostics, inspects a rendered preview, revises the source and renders a PNG sequence. Success includes the appearance of the delivered composition and the cost of revising it.

- **Authoring contract.** The versioned JSON schemas and exact-ID asset catalogue describe what the CLI accepts. Invalid inputs fail before Blender launches, with enough source context for a targeted repair.
- **Production output.** A single scene, modular project or independently selected shot produces isolated artifacts, an editable Blender scene and a completion manifest. Equivalent inputs compile deterministically.
- **Reference work.** A readable title reveal, a fully framed product pedestal and a chart with distinguishable heights demonstrate the public workflow.
- **Distribution.** Qualify Linux amd64 first. The installed executable and supported Blender run locally. A fresh user can start from the packaged documentation and examples.
- **Agent value.** Measure brief completion, visual correctness, revision count and total authoring cost before making comparative claims.

Go owns compilation and orchestration. JSON carries data. Blender executes trusted glue against a bundled first-party asset pack. Live editing, RAG, hosted inference, arbitrary Python and third-party packs are outside the current scope. The developer's experimental Blender MCP installation is independent of the product.

The [original product definition](.planning/PROJECT.md), [architecture](.planning/ARCHITECTURE.md) and [historical acceptance matrix](.planning/REQUIREMENTS.md) preserve the detailed scope, requirement IDs and earlier evidence. Current qualifications are tracked in the [roadmap](ROADMAP.md).
