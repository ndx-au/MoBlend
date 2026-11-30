---
name: moblend-prune
description: Report project storage and ask whether to prune verified intermediate PNGs after delivering a MoBlend movie, including movies encoded outside blendctl.
---

# MoBlend movie handoff and pruning

After every video you produce, run `blendctl storage` and report the absolute movie path, measured roots, total allocated project space, movie size, intermediate frame count and allocation, estimated reclaimable space, and any unmeasured locations. Ask for a keep-or-prune decision at the handoff. Keeping frames preserves the option to reuse them on later edits.

For an export produced with `blendctl export`, use its returned movie and job paths. Include a distinct output root if it is relevant to project usage:

```text
blendctl storage MOVIE --project PROJECT_ROOT --output OUTPUT_ROOT --job JOB
blendctl prune MOVIE --project PROJECT_ROOT --output OUTPUT_ROOT --job JOB > PLAN.json
```

Omit `--output` when the project root covers all requested storage. The read-only plan identifies the individual paths eligible to remove. Show the list or give the user the plan file, identify the delivered movie, and include the estimate and effect. Ask whether they want to remove those exact files or keep them. Removing frames can require rerendering them before a segment edit or fresh export.

For an externally encoded movie, run `blendctl storage MOVIE --project PROJECT_ROOT --frames-dir FRAME_DIR` with the actual intermediate directory when known. Report uncertainty about ownership and whether a verified prune plan is available. If no files qualify, still ask whether the user wants to keep the frames or have their ownership checked for a future prune. Keep the frames while ownership is unresolved.

Apply only after an explicit affirmative reply covering the listed files. Pending consent, a decline, or no reply leaves the files intact. Use the same plan file and the `approval_sha256` it reported:

```text
blendctl prune --apply PLAN.json --approve SHA256
```

Report the removed paths, observed project allocation reduction, remaining size and verified frame availability. If files are skipped or the apply is interrupted, show what remains. A retry may use the same approved plan. A different plan requires fresh approval.
