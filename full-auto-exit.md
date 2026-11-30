# Full-Auto Exit Report

- **Repository** `ndx-au/MoBlend` on `main`
- **Started UTC** `2026-11-30T10:12:17Z` · **Finished UTC** `2026-11-30T11:32:41Z`
- **Start revision** `741db643518576dd704ee170f7330652d39720ae` · **End revision before this report** `6dd8fdb3f8445c462fc9f69c0b4dd3e80a4d2427`
- **Overall outcome** `ALL_CLEAN`
- **Phases** 10 clean · 0 partial · 0 blocked · 0 unplanned

## Phase outcome matrix

| Phase | Milestone | Status | Fix passes this run | Slices closed / total | Evidence |
| --- | --- | --- | --- | --- | --- |
| P00 | M009 | PHASE_CLEAN | 0 | 4 / 4 | [Existing package qualification](https://github.com/ndx-au/MoBlend/issues/5) |
| P01 | M009 | PHASE_CLEAN | 0 | 4 / 4 | [Existing authoring qualification](https://github.com/ndx-au/MoBlend/issues/9) |
| P02 | M009 | PHASE_CLEAN | 0 | 2 / 2 | [Existing framing qualification](https://github.com/ndx-au/MoBlend/issues/11) |
| P03 | M009 | PHASE_CLEAN | 0 | 3 / 3 | [Existing transparent output qualification](https://github.com/ndx-au/MoBlend/issues/14) |
| P04 | M009 | PHASE_CLEAN | 0 | 3 / 3 | [Existing editable prism qualification](https://github.com/ndx-au/MoBlend/issues/17) |
| P05 | M009 | PHASE_CLEAN | 0 | 3 / 3 | [Existing shot revision qualification](https://github.com/ndx-au/MoBlend/issues/20) |
| P06 | M010 | PHASE_CLEAN | 1 | 4 / 4 | [Independent render and package replay](https://github.com/ndx-au/MoBlend-tests/blob/c8e3f0ea2940fb2e30c86710775433f48ac91554/p06/results/pass2/gate-report.md) |
| P07 | M010 | PHASE_CLEAN | 0 | 4 / 4 | [Independent recovery and segment replay](https://github.com/ndx-au/MoBlend-tests/blob/1275f9f62833c9a2b630eff8355cfdc49fdcf39b/p07/results/pass1/gate-report.md) |
| P08 | M010 | PHASE_CLEAN | 0 | 4 / 4 | [Independent delivery and prune replay](https://github.com/ndx-au/MoBlend-tests/blob/efa3fd9e299bb996d31cdfae3b49a2a6b689aa2b/p08/results/pass1/gate-report.md) |
| P09 | M010 | PHASE_CLEAN | 0 | 5 / 5 | [Independent lighting and motion replay](https://github.com/ndx-au/MoBlend-tests/blob/ffc5c3910a0c2c514484ec2807ff2b2579ba79da/p09/results/pass1/gate-report.md) |

The coordinator checked existing evidence and live closures for P00–P05. Separate implementation and verification agents exercised P06–P09. The final [roadmap state](ROADMAP.state.json) records all 36 live issue closures as completed and links the evidence for each slice.

- P06 qualified native packaged EEVEE on all 240 HD toy-plane frames. One fix pass corrected the archive’s reported Blender build. A fresh reviewer repeated the render and signed packaging checks.
- P07 resumed an interrupted sequence and repaired invalid PNGs. A bounded title edit rerendered 19 frames and reused 221. All 240 decoded frames matched the clean reference. The comparison caught a deliberately stale boundary frame.
- P08 independently exported and decoded the three ten-second silent 1080p films at their expected frame counts. The handoff reports project allocation and offers pruning for the listed intermediates. Disposable-copy tests covered retention, specific approval, protected files, partial cleanup and retry. The movie decoded and the editable scene reopened after pruning.
- P09 passed lighting review on all six welcome cuts, verified offline HDRI relocation and decoded all 120 frames of the combined 108-pylon scene. The grouped relay reduced the scene’s animation tracks from 52 to 38 and met all motion thresholds.

## Unresolvable blockers and deferred items

No roadmap blockers remain. The hosted privileged `linux-qualify` job on the final implementation candidate remained queued at closeout. The corresponding hosted Go job passed, and the independent gates used the exact local Linux qualification paths, including signed packaging and Blender 5.3.0. Runner-group inspection returned HTTP 403 for the agent account. An organization runner maintainer can check queue capacity or assignment separately. [Hosted run](https://github.com/ndx-au/MoBlend/actions/runs/46408661935)

## Retained phase-fix files

None. The independent P06 recheck verified F01 closed and removed its ledger.

## Resume order

The current roadmap is complete. The hosted runner queue is the only infrastructure follow-up recorded by this run.
