# MoBlend roadmap

Revision 2026-11-29 · [PRD](PRD.md) · [delivery workflow](AGENTS.md) · [workslice format](.github/ISSUE_TEMPLATE/workslice.md)

The existing Linux alpha is the baseline. Historical M000–M008 and their phase evidence retain their original IDs under [.planning](.planning/ROADMAP.md). P00 starts the issue-backed workflow. GitHub Issues is enabled. At audit time there were no open or closed issues. The slices below are proposals awaiting real mappings. Generate ROADMAP.state.json after mapping every required P00 slice and fetching its issue.

## M009 — A dependable Linux alpha

### P00 — Qualify the public Linux workflow

Entry requires the alpha source, a Linux amd64 runner and Blender 5.3.0. Scope covers the PRD authoring contract, reference work and distribution. Baseline at f03e0b3. Inspect the [three public examples at frame 24](docs/reviews/2026-11-29-examples.jpg), left to right title, pedestal and chart.

| Proposed slice | Dependency | Acceptance and known-bad control |
|---|---|---|
| P00-S01 · Match validation to the published schema and asset catalogue | None | Positive scenes and modular inputs retain their meaning. Missing camera location, a fourth vector element and a 999-bar chart fail before Blender with precise source diagnostics. Exercise invalid and boundary values through the CLI. |
| P00-S02 · Repair the three public examples | None | Render the packaged title, pedestal and chart at presentation size and at representative animation frames. A reviewer can read the title, see the entire product and distinguish bar heights. Review the baseline plate with the same rubric and record failed criteria. |
| P00-S03 · Make Linux qualification repeatable | None | Qualify a signed-policy-compatible packaging harness, extracted binary and saved-scene reopen on pinned Blender. A trusted CI job fails when Blender is missing. Preserve Go-only checks and exercise the documented package path in a fresh directory. |
| P00-S04 · Independently qualify the integrated revision | S01–S03 | A reviewer reruns all three gates at one revision through the package. Require valid scenes to render, invalid scenes to fail, meaningful review of actual frames and evidence for every closure. |

### P01 — Measure agent authoring and revision

Entry requires P00 acceptance and access to an agreed model and harness. Freeze 12 supported briefs plus unsupported controls, a visual rubric and paired direct-Blender and MoBlend instructions. Use the same model, budget and revision policy. Gate on at least 10/12 visually accepted MoBlend outcomes within two revisions, correct rejection of unsupported briefs, independent scoring, and measured tokens and elapsed time through visual acceptance. Include failed attempts and report uncertainty. Publish the observed comparison even if it disfavors MoBlend. Plan slices at phase entry.

Defer catalogue expansion and platform claims until these results justify them. The [historical backlog](.planning/BACKLOG.md) records other ideas.
