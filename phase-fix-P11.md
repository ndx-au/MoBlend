# Phase Fix Ledger — P11

- **Phase:** P11 — Author and validate the same bindings across CLI entry points
- **Pass:** 3
- **Reviewed UTC:** 2026-12-01T04:57:59Z
- **Reviewed revision:** `c090b801b23eba8d719ff5a03df3cd8c13437cfc` (`main`)
- **Verdict:** NEEDS_FIXES
- **Summary:** 1 open · 3 verified fixed · 0 regressed
- **Full-auto repair passes used:** 2 of 2

[Independent archive replay, commands and report](https://github.com/ndx-au/MoBlend-tests/blob/5c67980cb83d6abb57c9acd5a527f5297206cd29/p11/results/pass3/gate-report.md)

## Slice audit

| Slice | Issue | GitHub state | Tested revision | Status |
| --- | --- | --- | --- | --- |
| P11-S01 | [#44](https://github.com/ndx-au/MoBlend/issues/44) | CLOSED | `c090b80` | PASS · F01 verified fixed |
| P11-S02 | [#45](https://github.com/ndx-au/MoBlend/issues/45) | OPEN | `c090b80` | FAIL · F02 and F03 verified fixed, F04 open |
| P11-S03 | [#46](https://github.com/ndx-au/MoBlend/issues/46) | OPEN | `c090b80` | Gate failed on syntax parity |

## Open findings

- [ ] **F04** (Major) · **Slice** P11-S02 (#45) · `internal/spec/decode.go` and `internal/spec/schema_check.go`
  - **First seen / last checked** Pass 3 (`c090b80`).
  - **Defect** Typed scene decoding accepts a case-folded material resource binding key while the exported schema requires the documented spelling.
  - **Reproduce** Run `python3 case-boundary.py EXTRACTED_BLENDCTL FIXTURE_ROOT/test_010` from the [independent replay](https://github.com/ndx-au/MoBlend-tests/blob/5c67980cb83d6abb57c9acd5a527f5297206cd29/p11/results/pass3/gate-report.md). The script changes only the spelling of `objects[0].material_resource_uuid` in the prepared case, retaining the same UUID.
  - **Expected and observed** The exported scene schema rejects `Material_Resource_UUID` as an additional property at `objects[0]`. The CLI exits 0 and reports `ok: true`. Correct spelling passes both. An unrelated key fails both.
  - **Required to close** Enforce the case-sensitive authored resource field names before Go's typed decode can match variants. Exercise standalone and modular binding syntax against both validators and replay the independent gate. The current full-auto repair cap is exhausted. [Issue evidence](https://github.com/ndx-au/MoBlend/issues/45#issuecomment-7301264184)

## Verified fixed (awaiting full phase clearance)

- [x] **F01** · First seen Pass 1 (`68dca3d`), verified again Pass 3 (`c090b80`). Missing primary role, unsupported format and ignored-only textures fail resource binding checks. Preview and render reject seeded controls before Blender starts. [Issue evidence](https://github.com/ndx-au/MoBlend/issues/44#issuecomment-7301264640)
- [x] **F02** · First seen Pass 1 (`68dca3d`), verified again Pass 3 (`c090b80`). Empty, null and malformed explicit child UUIDs fail both validators. Omission and valid explicit UUIDs pass. [Issue evidence](https://github.com/ndx-au/MoBlend/issues/45#issuecomment-7301264184)
- [x] **F03** · First seen Pass 2 (`8a49b04`), verified fixed Pass 3 (`c090b80`). Null children or provenance, short spatial dimensions and invalid pack asset type fail both validators. CLI diagnostics name the affected field. [Issue evidence](https://github.com/ndx-au/MoBlend/issues/45#issuecomment-7301264184)

## Exit gate and known-bad controls

| Gate | Passing checks | Known-bad controls | Result |
| --- | --- | --- | --- |
| Fresh author | Isolated pass 1 author workflow replayed on the extracted archive and rendered a complete frame | Unapproved resource roots failed | PASS |
| Syntax parity | Focused corpus and all F02/F03 controls agreed | Draft 2020-12 rejects the miscapitalized binding key, CLI accepts it (F04) | FAIL |
| Binding semantics | Approved roots pass, valid sibling stays usable | Missing root, wrong role, damaged companion, unsupported format and missing primary fail before Blender | PASS |
| Canonical relocation | Equivalent compiled bytes identical | Changed world rotation differs | PASS |
