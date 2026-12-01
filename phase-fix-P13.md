# Phase Fix Ledger — P13

- **Phase:** P13 — Select and prepare a verified local library
- **Pass:** 1
- **Reviewed UTC:** 2026-12-01T05:29:00Z
- **Reviewed revision:** `72c4365107b050875219d7167bd073c84b6d3224`
- **Verdict:** NEEDS_FIXES
- **Summary:** 2 open · 0 verified fixed · 0 regressed

## Slice audit

| Slice | Issue | GitHub state | Result |
| --- | --- | --- | --- |
| P13-S01 | #52 | Completed | Rooted provenance, overrides, loose index and offline discovery passed |
| P13-S02 | #53 | Reopened | F01 overwrites an authored definition |
| P13-S03 | #54 | Reopened | F02 reports success and leaves the definition unverifiable |
| P13-S04 | #55 | Open | Frozen replay passed. Two preservation controls failed. P11-S03 #46 remains open |

## Open findings

- [ ] **F01** (Major) — **Slice** P13-S02 (#53) · `internal/resdef/prepare.go`
  - **First seen and last checked** pass 1 at `72c4365`.
  - **Defect.** A schema-valid payload destination can name its own definition or a loaded parent pack. Preparation reports success and replaces the definition with unrelated verified HTTPS bytes.
  - **Reproduce.** Run the published `definition-destination.py` against the extracted CLI in a fresh directory.
  - **Expected and observed.** Expected failure before any request and unchanged sidecars. Each case returned success, made one request and altered the named sidecar.
  - **Required to close.** Reject graph-definition destinations before acquisition, including filesystem aliases, and report the source and role. Verify unchanged definition bytes and retain normal cold, warm and interrupted-transfer behavior. [Issue reproduction](https://github.com/ndx-au/MoBlend/issues/53#issuecomment-7301820203)
- [ ] **F02** (Major) — **Slice** P13-S03 (#54) · `internal/resdef/refresh.go`
  - **First seen and last checked** pass 1 at `72c4365`.
  - **Defect.** Refreshing a definition whose payload path is the definition itself writes a digest of its earlier bytes, invalidating the resulting definition.
  - **Reproduce.** Run the published `definition-refresh.sh` against the extracted CLI, frozen avocado definition and a fresh directory.
  - **Expected and observed.** Expected rejection and unchanged definition. Refresh exited 0, changed the file and immediate hash verification exited 1 with `RESDEF_SHA256_MISMATCH`.
  - **Required to close.** Reject destinations that refer to the definition refreshed, including filesystem aliases, before mutation. Keep normal refresh and dependent hash verification working. [Issue reproduction](https://github.com/ndx-au/MoBlend/issues/54#issuecomment-7301820224)

## Exit gate and controls

| Check | Passing case | Adverse control |
| --- | --- | --- |
| Discovery | Stool provenance, context and override returned correctly | Wrong expected provider and source rejected |
| Preparation | 12 pinned files, 14,264,245 bytes, 12 cold requests, zero warm | Interrupted companion retried in isolation. Bad pins, missing companion and path and downgrade controls rejected. Definition destinations failed the preservation assertion |
| Refresh | Case 008 UUID/provenance retained and updated graph hash verified | Authored metadata mutation and missing or escaping payloads rejected. Self-referential refresh failed the preservation assertion |
| Offline | Four frozen cases validated, compiled and rendered under socket denial | Missing local data failed validation |

[Independent replay, archive checksum, command outputs and manifests](https://github.com/ndx-au/MoBlend-tests/blob/e085c4982c0122a402db85b3e4cacce06afda03d/p13/results/pass1/gate-report.md)
