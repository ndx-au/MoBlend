# Full-Auto Exit Report

- **Repository** `ndx-au/MoBlend` (`main`)
- **Started UTC** 2026-12-01T04:09:38Z · **Finished UTC** 2026-12-01T06:00:02Z
- **Start revision** `571a76481d9ed16b0879398faab2d3400dbfd2d8` · **Last reviewed revision before this report** `81acd026d1644ed520bc8960197512a5d1def0ac`
- **Overall outcome** `PARTIAL_WITH_BLOCKERS`
- **Phases** 11 clean · 1 partial · 3 blocked at formal qualification · 0 unplanned
- **Workslices** 49 of 54 closed as completed, with linked evidence for every closure

## Phase outcome matrix

| Phase | Milestone | Status | Fix passes used | Slices closed / total | Retained fix ledger | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| P00 | M009 | PHASE_CLEAN | 0 this run | 4 / 4 | None | Historical Linux alpha qualification verified against live closures and evidence. |
| P01 | M009 | PHASE_CLEAN | 0 this run | 4 / 4 | None | Historical paired authoring gate verified against live closures and evidence. |
| P02 | M009 | PHASE_CLEAN | 0 this run | 2 / 2 | None | Historical guide gate verified against live closures and evidence. |
| P03 | M009 | PHASE_CLEAN | 0 this run | 3 / 3 | None | Historical transparent-frames gate verified against live closures and evidence. |
| P04 | M009 | PHASE_CLEAN | 0 this run | 3 / 3 | None | Historical editable-prism gate verified against live closures and evidence. |
| P05 | M009 | PHASE_CLEAN | 0 this run | 3 / 3 | None | Historical shot revision gate verified against live closures and evidence. |
| P06 | M010 | PHASE_CLEAN | 0 this run | 4 / 4 | None | Historical packaged renderer gate verified against live closures and evidence. |
| P07 | M010 | PHASE_CLEAN | 0 this run | 4 / 4 | None | Historical render recovery gate verified against live closures and evidence. |
| P08 | M010 | PHASE_CLEAN | 0 this run | 4 / 4 | None | Historical delivery and storage gate verified against live closures and evidence. |
| P09 | M010 | PHASE_CLEAN | 0 this run | 5 / 5 | None | Historical lighting and motion gate verified against live closures and evidence. |
| P10 | M011 | PHASE_CLEAN | 0 | 3 / 3 | None | Studio HDRI preview, sequence, offline reopen and 18 resumed frames independently verified. [Gate](https://github.com/ndx-au/MoBlend/issues/43#issuecomment-7300668474) |
| P11 | M011 | PARTIAL | 2 | 1 / 3 | [Ledger](phase-fix-P11.md) | F01–F03 fixed. F04 survives pass 3. [Gate](https://github.com/ndx-au/MoBlend/issues/46#issuecomment-7301265092) |
| P12 | M011 | BLOCKED | 0 | 3 / 4 | None | Native swatch, editable models and offline reopen independently passed. Formal gate needs P11. [Gate](https://github.com/ndx-au/MoBlend/issues/51#issuecomment-7301533570) |
| P13 | M011 | BLOCKED | 1 | 3 / 4 | [Ledger](phase-fix-P13.md) | Both preservation findings independently fixed. Twelve verified files fetched once, zero warm requests, four offline renders. Formal gate needs P11. [Gate](https://github.com/ndx-au/MoBlend/issues/55#issuecomment-7301999669) |
| P14 | M011 | BLOCKED | 1 | 3 / 4 | [Ledger](phase-fix-P14.md) | Independent package replay and author evidence passed, including the repaired PNG verifier. Formal gate needs P11–P13. [Gate](https://github.com/ndx-au/MoBlend/issues/59#issuecomment-7302337886) |

## Unresolvable blockers and deferred gates

- **B01 — Fix cap exceeded (2 passes).** P11-S02 #45 and P11-S03 #46 remain open. The CLI accepts `objects[0].Material_Resource_UUID` in case 010 and reports successful validation. The exported schema rejects that key. Correctly spelled bindings and stricter payload checks supported P12–P14 implementation. In a follow-up run, reject case variants before Go's typed decoder matches them, expand exact-key parity tests, and replay P11 independently on an extracted package. [P11 F04 reproduction](https://github.com/ndx-au/MoBlend/issues/45#issuecomment-7301264184)
- **B02 — Upstream dependency.** P12-S04 #51 and P13-S04 #55 remain open pending P11-S03 #46. Their technical checks passed independently. After P11 clears, reviewers must confirm the gates against the repaired candidate and close both issues with fresh evidence.
- **B03 — Upstream dependency.** P14-S04 #59 remains open pending #46, #51 and #55. The historical and candidate measurements and known-bad controls remain available for independent review on the repaired candidate. P14 incurred no unresolved technical finding of its own. [P14 gate](https://github.com/ndx-au/MoBlend/issues/59)

## Retained phase fix ledgers

- [P11](phase-fix-P11.md) retains one open product finding, F04, after the two-pass cap.
- [P13](phase-fix-P13.md) and [P14](phase-fix-P14.md) preserve verified fixes while their formal gates remain open.

## Resume order

1. Fix P11 F04 and independently qualify the exact field and schema parity before closing #45 and #46.
2. Re-run affected P12 and P13 checks against the repaired package, close #51 and #55 on evidence, and remove any resolved ledger when its phase clears.
3. Re-run P14's integrated checks and controls on that candidate, close #59 on evidence, and reconcile the roadmap.
