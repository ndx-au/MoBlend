# Phase Fix Ledger — P11

- **Phase:** P11 — Author and validate the same bindings across CLI entry points
- **Pass:** 2
- **Reviewed UTC:** 2026-12-01T04:47:01Z
- **Reviewed revision:** `8a49b046ce59ed51d70c2bbbec27d3964affc0f8` (`main`)
- **Verdict:** NEEDS_FIXES
- **Summary:** 1 open · 2 verified fixed · 0 regressed

[Independent archive replay, commands and report](https://github.com/ndx-au/MoBlend-tests/blob/95c31ec9751d6355eb4bbcd86d53ed56e5bd08b3/p11/results/pass2/gate-report.md)

## Slice audit

| Slice | Issue | GitHub state | Tested revision | Status |
| --- | --- | --- | --- | --- |
| P11-S01 | [#44](https://github.com/ndx-au/MoBlend/issues/44) | CLOSED | `8a49b04` | PASS · F01 verified fixed |
| P11-S02 | [#45](https://github.com/ndx-au/MoBlend/issues/45) | OPEN | `8a49b04` | FAIL · F02 verified fixed, F03 open |
| P11-S03 | [#46](https://github.com/ndx-au/MoBlend/issues/46) | OPEN | `8a49b04` | Gate pending |

## Open findings

- [ ] **F03** (Major) · **Slice** P11-S02 (#45) · `internal/resdef/resolve.go`
  - **First seen / last checked** Pass 2 (`8a49b04`).
  - **Defect** Runtime resource syntax validation accepts malformed records rejected by the installed schema.
  - **Reproduce** Run `python3 boundary.py EXTRACTED_BLENDCTL PREPARED_FIXTURE_ROOT` from the [independent replay directory](https://github.com/ndx-au/MoBlend-tests/blob/95c31ec9751d6355eb4bbcd86d53ed56e5bd08b3/p11/results/pass2/gate-report.md). The script copies the pinned brick payloads and compares the exported Draft 2020-12 resource schema with `blendctl resdef validate INPUT --verify-hashes`.
  - **Expected and observed** Both validators should reject explicit null containers, invalid spatial dimensions and illegal enum values. The schema rejects a pack with `children: null`, a sidecar with `provenance: null` or `spatial.dimensions_m: [1,2]`, and a pack with `asset_type: "invalid"`. The CLI exited 0 on all four. Correctly typed positive controls still pass.
  - **Required to close** Align CLI syntax with the published resource schema and retain valid omitted/default shapes. Cover the four known-bad controls alongside valid graph and scene binding workflows. [Issue evidence](https://github.com/ndx-au/MoBlend/issues/45#issuecomment-7301084682)

## Verified fixed (awaiting full phase clearance)

- [x] **F01** · First seen Pass 1 (`68dca3d`), verified Pass 2 (`8a49b04`). Missing primary file, unsupported primary format and ignored-only textures fail with `RESDEF_BINDING_PAYLOAD`. Preview and render reject seeded object controls before Blender. [Issue evidence](https://github.com/ndx-au/MoBlend/issues/44#issuecomment-7301083518)
- [x] **F02** · First seen Pass 1 (`68dca3d`), verified Pass 2 (`8a49b04`). Empty, null and malformed explicit child UUID values fail both validators. Omission and a valid explicit UUID pass both. [Issue evidence](https://github.com/ndx-au/MoBlend/issues/45#issuecomment-7301084682)

## Exit gate and known-bad controls

| Gate | Passing checks | Known-bad controls | Result |
| --- | --- | --- | --- |
| Fresh author | Isolated pass 1 author input revalidated and rendered on the new archive | Original unapproved-root regression rejected | PASS |
| Syntax parity | Four exported schemas and shipped corpus, including the explicit UUID boundary | Four malformed resource records still accepted by CLI (F03) | FAIL |
| Binding semantics | Approved roots pass with unaffected sibling | Missing root, wrong role, damaged companion, invalid primary and unsupported roots fail with sentinel untouched | PASS |
| Canonical relocation | Equivalent compiled bytes identical | Changed world rotation differs | PASS |
