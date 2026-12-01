# Phase Fix Ledger — P11

- **Phase:** P11 — Author and validate the same bindings across CLI entry points
- **Pass:** 1
- **Reviewed UTC:** 2026-12-01T04:36:00Z
- **Reviewed revision:** `68dca3daf543973e1bc4fee2718f97d91f46bff6` (`main`)
- **Verdict:** NEEDS_FIXES
- **Summary:** 2 open · 0 verified fixed · 0 regressed

[Independent archive replay, commands and report](https://github.com/ndx-au/MoBlend-tests/blob/2ac0f504d9deb27b7db633f093a2eec7c0c756e6/p11/results/pass1/gate-report.md)

## Slice audit

| Slice | Issue | GitHub state | Tested revision | Status |
| --- | --- | --- | --- | --- |
| P11-S01 | [#44](https://github.com/ndx-au/MoBlend/issues/44) | OPEN | `68dca3d` | FAIL · F01 |
| P11-S02 | [#45](https://github.com/ndx-au/MoBlend/issues/45) | OPEN | `68dca3d` | FAIL · F02 |
| P11-S03 | [#46](https://github.com/ndx-au/MoBlend/issues/46) | OPEN | `68dca3d` | Gate pending |

## Open findings

- [ ] **F01** (Major) · **Slice** P11-S01 (#44) · `internal/validate/resources.go`
  - **First seen / last checked** Pass 1 (`68dca3d`).
  - **Defect** The UUID binding validator checks asset type but allows an object without a primary file or with an unsupported primary format. A texture set containing only a role the renderer ignores also passed validation.
  - **Reproduce** In a disposable copy of the prepared 009 avocado sidecar change its only file's role `primary` to `companion`, then separately change format `glb` to `png`. Keep the UUID and pinned payload. Run `blendctl validate SCENE --json --asset-dir LIBRARY` and `blendctl preview SCENE --asset-dir LIBRARY --out OUT`.
  - **Expected and observed** Both cases should be rejected before Blender at the relevant binding or payload. Standalone, selected shots and all-shots all returned 0. Preview launched Blender and ended with `missing primary file` or `unsupported object format png`.
  - **Required to close** Enforce supported role and format requirements for scene bindings, preserving valid companion metadata and existing supported alternatives. Replay both mutations across standalone, selected and all-shot validation, and require a launch sentinel to remain untouched for invalid preview and render. [Issue evidence](https://github.com/ndx-au/MoBlend/issues/44#issuecomment-7300929148)
- [ ] **F02** (Major) · **Slice** P11-S02 (#45) · `internal/resdef/resolve.go`
  - **First seen / last checked** Pass 1 (`68dca3d`).
  - **Defect** Explicit empty child UUID passes CLI while exported schema rejects it.
  - **Reproduce** Put `"children":[{"uuid":"","path":"brick.res.json"}]` in an otherwise valid pack next to the prepared brick sidecar. Run `blendctl resdef validate PACK --verify-hashes` and the Draft 2020-12 validator against `blendctl schema resdef`.
  - **Expected and observed** Both should reject the malformed explicit UUID. Schema did, CLI exited 0 with `OK (2 resource node(s))`. Omitting the UUID legitimately passed both.
  - **Required to close** Validate explicit child UUID values while preserving omission. Test malformed explicit values and omission in the installed parity corpus. [Issue evidence](https://github.com/ndx-au/MoBlend/issues/45#issuecomment-7300929119)

## Exit gate and known-bad controls

| Gate | Passing checks | Known-bad controls | Result |
| --- | --- | --- | --- |
| Fresh author | Two stool placements, brick texture and studio HDRI using package and sidecars only | Unapproved root rejected. Strength zero yielded a nearly black image | PASS |
| Schema | Four exported schemas, valid standalone and modular inputs, shipped parity corpus | Conflicting world selectors, malformed resource UUID, missing module UUID, null file format and malformed root rejected. Empty child UUID accepted in CLI | FAIL |
| Binding semantics | Selected and all-shot approvals, valid sibling unaffected | Missing root, wrong-role UUID, changed companion and disallowed library failed. Missing primary role and wrong format got through | FAIL |
| Canonical relocation | Equivalent emitted bytes identical | Changed rotation differed | PASS |
