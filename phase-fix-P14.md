# Phase Fix Ledger — P14

- **Phase:** P14 — Independently replay and measure the external-asset workflow
- **Pass:** 1
- **Reviewed UTC:** 2026-12-01
- **Reviewed revision:** `182e0b063feb7622cc12302c385d04e1e1105c66`. Candidate package code `ffb1941d1737a1468f2443e8f29ad5351834561c`.
- **Verdict:** NEEDS_FIXES
- **Summary:** 1 open · 0 verified fixed · 0 regressed

## Slice audit

- P14-S01 #56 reopened for F01.
- P14-S02 #57 remains completed. Historical cold/warm replay, failed author outcomes and summary recomputation passed.
- P14-S03 #58 remains completed. Candidate cold/warm replay, offline relocation, diagnostics, flat-swatch visual rejection and summary recomputation passed.
- P14-S04 #59 remains open for F01 and upstream #46, #51 and #55.

## Open findings

- [ ] **F01** (Major) — P14-S01 #56 · `MoBlend-tests/p14/replay/replay.py`, `manifest_evidence`.
  - First and last seen in pass 1. Harness `64de47b91f747bbb324ec9f5e46111138e1b4ec4`. Product `ffb1941`.
  - A truncated preview retaining its first 24 bytes passes the harness artifact verifier when the adjacent manifest is complete. The preview is unreadable. The same helper also backs evidence collection for actual author records.
  - Run `python3 p14/results/pass1/truncated-preview-control.py <fresh-candidate-008-record.json>` after the documented candidate cold replay. The control first checks the genuine PNG, then saves only its first 24 bytes in a copied job. Pillow rejects it with `Truncated File Read`. The harness incorrectly accepts it.
  - Require a fully decodable PNG with the original manifest, dimensions and fresh-path constraints intact. Extend the artifact controls against the same verification path and independently recheck recorded evidence. [Reproduction and raw observations](https://github.com/ndx-au/MoBlend-tests/blob/04d892c79f02ec9c4345e759a2c4c6d07680c754/p14/results/pass1/gate-report.md)

## Exit gate and controls

- Historical 011 uniquely failed in world setup in both fresh conditions and retained no accepted-preview time.
- Candidate completed all eight cold/warm previews, eight additional network-blocked previews, and eight relocated scene renders. Separate visual inspection accepted the four briefs and rejected the flat swatch with a complete manifest.
- Stale job, missing PNG, running manifest, altered 008 payload and unapproved 010 library failed. The unreadable PNG was the sole unexpectedly accepted control.
