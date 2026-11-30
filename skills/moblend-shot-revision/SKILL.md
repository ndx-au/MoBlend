---
name: moblend-shot-revision
description: Revise a single shot in an existing multi-shot MoBlend project using blendctl while strictly preserving shared modules and protected sibling shots. Use when editing one shot of an existing project.json production.
---

# MoBlend Single-Shot Revision

Modify one target shot in an existing MoBlend project without introducing regressions or unauthorized edits in shared modules or sibling shots.

## 1. Inspect the project boundary first

Never edit files before mapping the project structure:

```text
blendctl guide
blendctl inspect project.json
```

Identify:
- The **target shot** and its owning `*.entry.json` file.
- **Shared modules** (`shared.module.json`, etc.) imported by multiple shots.
- **Protected sibling shots** that must remain unchanged.

## 2. Edit only within the target shot's entry file

- Make your changes strictly inside the target shot's `*.entry.json` unless the user explicitly authorizes a shared-module change.
- Do **not** reformat, re-indent, or touch `project.json`, `shared.module.json`, or any sibling `*.entry.json`—even whitespace-only edits break source-hash preservation checks.
- Preserve existing scene settings (resolution, fps, `film_transparent`, frame range) and shared-module framing unless the brief asks to change them.

## 3. Validate the entire project, not just the target shot

Always run all-shot validation before rendering:

```text
blendctl validate project.json --all-shots --json
```

If validation fails, read `source` and `pointer` in the JSON diagnostic and fix only the owning field.

## 4. Render and visually verify the target shot

```text
blendctl render project.json --shot <TARGET_SHOT> --out out
```

Inspect representative frames (start, midpoint, and end—e.g. frames 1, 12, and 24) using `moblend-visual-qa`:
- Confirm the requested visual change is clearly delivered.
- Confirm preserved target properties (e.g., transparent corners, flush contact on shared pedestals, framing) remain intact.

## 5. Verify sibling preservation

Before handing off, confirm:
- Only the target shot's entry file changed (`git diff --stat` or source hashes).
- Every protected sibling still compiles to an identical **Runbook** (`scene_data.json`) via `blendctl compile project.json --shot <SIBLING> --out <TMP>`.
