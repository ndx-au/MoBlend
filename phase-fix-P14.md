# Phase Fix Ledger — P14

- **Phase:** P14 — Independently replay and measure the external-asset workflow
- **Pass:** 2
- **Reviewed UTC:** 2026-12-01T05:58:50Z
- **Reviewed revision:** `b4a8c3756e886cb4186d141bc4f351ec5bd95aa8`. Candidate package code `ffb1941d1737a1468f2443e8f29ad5351834561c`.
- **Verdict:** Technical pass. Formal gate blocked by predecessor issues.
- **Summary:** 0 open · 1 verified fixed · 0 regressed

[Independent archive replay, commands and report](https://github.com/ndx-au/MoBlend-tests/blob/cde577a1faf67005ea9d94077c3f0061da238e16/p14/results/pass2/gate-report.md)

## Slice audit

- P14-S01 #56 remains completed. The fixed verifier requires decoding PNG pixels and preserves the original manifest and fresh-path checks.
- P14-S02 #57 remains completed. The replay preserved the historical 011 failure and the four author outcomes.
- P14-S03 #58 remains completed. All eight candidate previews and relocated reopens passed. The payload, library and visual controls failed as expected.
- P14-S04 #59 remains open pending #46, #51 and #55.

## Verified fixed

- [x] **F01** · First seen in pass 1 at harness `04d892c`. Verified fixed in pass 2 at harness `f2f0f26` as published in `65cc1ab`. On the same independently replayed candidate job, the old checker accepted a 24-byte preview and the repaired checker rejected it. The candidate's original preview passed, and a renamed JPEG and wrong-width PNG failed. [Before, after and additional controls](https://github.com/ndx-au/MoBlend-tests/blob/cde577a1faf67005ea9d94077c3f0061da238e16/p14/results/pass2/gate-report.md)

## Exit gate and controls

- Historical cases 008–010 completed in both conditions. Case 011 failed in Blender world setup with no accepted-preview time.
- All four candidate briefs passed independent visual review twice. All eight relocated scenes reopened with network sockets blocked. Seven decoded pairs matched exactly. Warm 008 changed two channels by one level.
- Stale paths, missing artifacts, running manifests and truncated PNGs failed verification. Omitting a record stopped summary generation.
- The damaged 008 payload and rejected 010 library were identified. The flat swatch failed review despite a complete manifest.
- All eight original author observations and adjudications reproduced exactly.
- Retain this ledger until the formal gate closes. Resume at #46, then clear #51 and #55 before rerunning #59 at the resulting candidate revision.
