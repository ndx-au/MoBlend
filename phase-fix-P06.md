# Phase Fix Ledger — P06

- **Phase** `P06` — Trust the packaged render and its settings
- **Pass** 1
- **Reviewed UTC** 2026-11-30T10:24:01Z
- **Reviewed revision** `f84fcc1ec765b0828cc755b1d807467562adde3d` (`main`)
- **Verdict** `NEEDS_FIXES`
- **Summary** 1 open · 0 fixed · 0 regressed

## Slice audit

- **P06-S01** passed on the independently built package. [Issue #21](https://github.com/ndx-au/MoBlend/issues/21)
- **P06-S02** passed with real standalone preview, an eight-frame project shot and the full welcome render. [Issue #22](https://github.com/ndx-au/MoBlend/issues/22)
- **P06-S03** reopened for archive metadata. Local signed release, extract/render/reopen and controls passed. Hosted qualification remained queued. [Issue #23](https://github.com/ndx-au/MoBlend/issues/23#issuecomment-7275641111)
- **P06-S04** remains open for F01 and recheck. [Issue #24](https://github.com/ndx-au/MoBlend/issues/24#issuecomment-7275642092)

## Open findings

- [ ] **F01** (Major) — **Slice** `P06-S03` (#23) · **Ref** `scripts/release-linux-amd64.sh:111,152`
  - **First seen** Pass 1 (`f84fcc1`) · **Last checked** Pass 1 (`f84fcc1`)
  - **Defect** Archive metadata gives the historical Blender Beta as the tested build even when the archive's successful verification exercised a different binary. Plain snapshots also claim that tested build despite recording that the render check was skipped.
  - **Reproduce** Run `MOBLEND_BLENDER=/home/terence/.local/bin/blender scripts/release-linux-amd64.sh --snapshot --verify-render --out /tmp/p06-provenance-repro` on the pinned 5.3.0 Release executable. Extract the package and read its BUILD-INFO and README.
  - **Expected vs observed** The passing archive should identify build `02f0899d78e3` from its own render proof. It claims `5.3.0 Beta 7e7c173d45c8` with `render_check=passed`. Without `--verify-render`, it gives the same build with `render_check=not_run`.
  - **Required to close** Derive tested-build metadata from the actual render evidence, represent an unexecuted check accurately, align the packaged README, and rerun the productive and negative archive checks.

## Exit gate and known-bad controls

The baseline package reproduced the executable fallback, malformed frame acceptance, wrong default frame, phantom preview and wrong schema selection. The candidate passed those checks. Real-Blender wrappers that altered engine/sample sidecars were refused. Renaming frame 240 while retaining the same file count failed the independent checker. The signed lightweight-type control and missing-Blender control both failed as expected. The native welcome run itself completed and decoded all 240 1920×1080 frames, and both saved scenes reopened with settings matching the runtime sidecars and manifests. The archive tested-build comparison failed F01. [Full commands and independent artifact bundle](https://github.com/ndx-au/MoBlend-tests/blob/0012dc7f3b932560483b268175fb33e0caef7786/p06/results/pass1/gate-report.md)
