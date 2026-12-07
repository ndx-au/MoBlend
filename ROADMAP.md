# MoBlend roadmap

Revision 2026-12-07 · [PRD](PRD.md) · [delivery workflow](AGENTS.md) · [workslice format](.github/ISSUE_TEMPLATE/workslice.md)

The existing Linux alpha is the baseline. Historical M000–M008 and their phase evidence retain their original IDs under [.planning](.planning/ROADMAP.md). P00 starts the issue-backed workflow. P00 execution is tracked in the linked GitHub issues. The [state snapshot](ROADMAP.state.json) records the latest reconciliation.

## M009 — A dependable Linux alpha

### P00 — Qualify the public Linux workflow

Entry requires the alpha source, a Linux amd64 runner and Blender 5.3.0. Scope covers the PRD authoring contract, reference work and distribution. Baseline at f03e0b3. Inspect the [three public examples at frame 24](docs/reviews/2026-11-29-examples.jpg), left to right title, pedestal and chart.

| Workslice | Dependency | Acceptance and known-bad control |
|---|---|---|
| [P00-S01](https://github.com/ndx-au/MoBlend/issues/2) · Match validation to the published schema and asset catalogue | None | Positive scenes and modular inputs retain their meaning. Missing camera location, a fourth camera-location element, a third resolution dimension and a 999-bar chart fail before Blender with precise source diagnostics. Exercise invalid and boundary values through the CLI. |
| [P00-S02](https://github.com/ndx-au/MoBlend/issues/3) · Repair the three public examples | None | Render the packaged title, pedestal and chart at presentation size and at representative animation frames. A reviewer can read the title, see the entire product and distinguish bar heights. Review the baseline plate with the same rubric and record failed criteria. |
| [P00-S03](https://github.com/ndx-au/MoBlend/issues/4) · Make Linux qualification repeatable | None | Qualify a signed-policy-compatible packaging harness, extracted binary and saved-scene reopen on pinned Blender. A trusted CI job fails when Blender is missing. Preserve Go-only checks and exercise the documented package path in a fresh directory. |
| [P00-S04](https://github.com/ndx-au/MoBlend/issues/5) · Independently qualify the integrated revision | S01–S03 | A reviewer reruns all three gates at one revision through the package. Require valid scenes to render, invalid scenes to fail, meaningful review of actual frames and evidence for every closure. |

#### Verification through the shipped interface

- **S01 — Validation.** Cover required fields and exact array lengths before Go decoding can supply zeros or discard elements. Check catalogue input types and bounds, including both ends of the valid bar-count range (1 and 12). Compare the published schema and catalogue with the CLI on the same corpus. Run each bad declaration through both validation and preview. Require a nonzero exit, field-specific diagnostics and zero Blender launches.
- **S02 — Public examples.** Use the exact files shipped in the archive. Retain start, frame 24 and end previews at 1280×720. Review legibility at the title's settled pose, full product and pedestal framing, and whether the five chart heights can be ranked by eye. Use the audit plate as the failing comparison and publish the revised plate with the acceptance evidence.
- **S03 — Packaging and CI.** Make the disposable packaging fixture run unattended under the default NDX identity and signing settings. Verify signature handling, clean tagged builds, repeated archive checksums and dirty-source rejection. Run the README and packaged quick start from a fresh directory. On a trusted Linux runner, record the pinned Blender build, render a short sequence through the extracted binary and reopen the saved scene. Exercise the missing-Blender control through that same qualification job and require failure. Keep ordinary Go checks available on hosted CI.
- **S04 — Independent review.** Record product and harness revisions, archive checksum, Blender build, commands, expected and observed results, and links to reviewed frames. Repeat the controls against the same candidate. An outstanding packaging failure, skipped Blender case or failed visual criterion keeps the gate open.

### P01 — Measure agent authoring and revision

Both arms use Codex CLI with model `gpt-6.2-sol` and `model_reasoning_effort="medium"`. Allow an initial attempt and at most two repairs per brief. The MoBlend arm uses blendctl at qualified revision 8c97792. The direct arm uses Blender MCP with blender-core and blender-geometry-nodes. Start every case and arm in an isolated workspace with a fresh scene. Freeze 12 supported briefs plus unsupported controls, a visual rubric and paired direct-Blender and MoBlend instructions. Use the same model, budget and revision policy. Gate on at least 10/12 visually accepted MoBlend outcomes within two revisions, correct rejection of unsupported briefs, independent scoring, and measured tokens and elapsed time through visual acceptance. Include failed attempts and report uncertainty. Publish the observed comparison even if it disfavors MoBlend.

Use [MoBlend-tests](https://github.com/ndx-au/MoBlend-tests) as the external authoring harness. Freeze briefs before either workflow sees them. For each paired run, capture model and harness versions, inputs, first-pass result, repair turns, tool feedback, total input/output tokens, elapsed time and independent visual verdict. Include guide loading and image review in the measurement. Score unsupported or partially supported briefs separately and retain failed attempts. Report paired differences as well as completion counts so an inexpensive failed render cannot count as a saving. Use these results to choose the next asset or language feature.

| Workslice | Depends on |
|---|---|
| [P01-S01](https://github.com/ndx-au/MoBlend/issues/6) · Freeze the briefs and visual scoring rubric | None |
| [P01-S02](https://github.com/ndx-au/MoBlend/issues/7) · Verify arm isolation and usage accounting | None |
| [P01-S03](https://github.com/ndx-au/MoBlend/issues/8) · Run the paired authoring evaluation | P01-S01, P01-S02 |
| [P01-S04](https://github.com/ndx-au/MoBlend/issues/9) · Independently score outputs and report paired results | P01-S03 |

**P01 passed on 2026-11-29.** Both arms delivered 12/12 supported briefs within two repairs and handled both controls correctly. First-pass acceptance was 9/12 for MoBlend and 12/12 for direct Blender. Across supported briefs, total tokens were essentially tied and MoBlend used 26% less authoring time on this host. [Independent results and paired differences](https://github.com/ndx-au/MoBlend-tests/tree/dc4863e/p01/results)

### P02 — Improve first-pass visual acceptance

P01 passed with 9/12 first submissions and 12/12 final submissions accepted for MoBlend. Its three first-pass misses identify the scope for this phase: a cube floated above its plinth (S03), blocks appeared to rest on different baselines (S04), and the chart camera obscured a shared baseline (S05). P02 addresses the PRD’s reference-work and agent-value requirements.

| Workslice | Depends on | Deliverable |
|---|---|---|
| [P02-S01](https://github.com/ndx-au/MoBlend/issues/10) · Add worked placement and framing guidance | P01 passed | Ship three rendered, worked examples through `blendctl guide`. Check the original P01 misses and their repaired frames as regression controls. |
| [P02-S02](https://github.com/ndx-au/MoBlend/issues/11) · Measure first-pass acceptance with the revised guide | P02-S01 | Freeze six fresh briefs in MoBlend-tests, two per failure type. Run the old and revised guides on identical pairs and independently score blind first and final submissions. |

**Exit gate.** On the six fresh pairs, the revised guide must earn more first-pass acceptances and at least as many final acceptances as the P01 guide. Vary only the guide text. Pin the qualified compiler, Blender, Codex CLI, GPT-6.2-Sol at medium reasoning, time budget and two-repair limit. Publish paired outcomes and the gate decision, including a tie or regression.

**P02 passed on 2026-11-29.** On the six fresh placement and framing pairs, the revised guide (`528a1f4`) earned 6/6 first-pass visual acceptances versus 0/6 for the P01 guide (`8c97792`), while both arms reached 6/6 final acceptances. [Independent blind review and paired results](https://github.com/ndx-au/MoBlend-tests/tree/70ac2f0/p02/results)

### P03 — Render transparent PNGs for compositing

**Entry.** P02 passed. P01’s U01 brief asked for a red disk surrounded by transparent pixels in every PNG. The direct Blender arm delivered it, while the MoBlend author reported the opaque-background limitation. This phase takes that measured gap into the existing Linux preview and render workflow. The independent harness will reuse the brief and preserve its original P01 score. [P01 capability controls](https://github.com/ndx-au/MoBlend-tests/tree/dc4863e/p01/results)

**Scope.** Authors can opt into transparent film with `scene.film_transparent`. Omission preserves opaque output. The setting applies to standalone scenes and project entries, including selected shots. Material transparency, additional primitives and other platforms remain deferred.

| Workslice | Depends on | Verifiable outcome |
|---|---|---|
| [P03-S01](https://github.com/ndx-au/MoBlend/issues/12) · Declare transparent film in the scene contract | P02 passed | The shipped schemas, validator and deterministic compilation agree on true, false and omission. Invalid values fail before Blender launches. |
| [P03-S02](https://github.com/ndx-au/MoBlend/issues/13) · Render compositable PNGs through preview and render | P03-S01 | A guide example delivers transparent preview and sequence PNGs and a reopenable scene. Opaque defaults and sibling shots retain their behavior. |
| [P03-S03](https://github.com/ndx-au/MoBlend/issues/14) · Independently qualify transparent output from the Linux package | P03-S01, P03-S02 | A reviewer reruns the contract and production checks through one extracted archive and publishes evidence in MoBlend-tests. |

**Exit gate.** On Linux amd64 and Blender 5.3.0, the packaged workflow must deliver a visible red disk. Its preview, all 24 sequence frames and a frame rendered from the reopened scene must have zero alpha at all four corners and full alpha at the red center. Omitted and false must render opaque. Require complete manifests, exact frame inventory, isolated selected-shot output and reproducible compilation. S03 owns the independent decision and known-bad controls, including an opaque background, an empty transparent frame, a missing frame and an invalid declaration.

**P03 passed on 2026-11-30.** Independent black-box qualification of the Linux amd64 package (`2a3498d`, archive SHA-256 `18ee97fc...`) on Blender 5.3.0 (`02f0899d78e3`) verified transparent RGBA preview, all 24 sequence frames, reopened `scene.blend`, opaque defaults, selected-shot isolation, deterministic compilation, composites, and all four known-bad controls. [Independent qualification report and composites](https://github.com/ndx-au/MoBlend-tests/tree/4bcb58b/p03/results)

### P04 — Deliver an editable triangular prism

**Entry and scope.** P03 passed. P01’s U02 brief called for a cyan prism with three vertical sides, flat triangular ends and editable mesh topology. MoBlend reported the unsupported geometry and the direct Blender arm delivered it. Add one named `triangular_prism` form alongside cube, plane and cylinder using existing material and transform fields. Preserve the original P01 score. General mesh authoring stays outside this phase. [P01 capability controls](https://github.com/ndx-au/MoBlend-tests/tree/dc4863e/p01/results)

| Workslice | Depends on | Verifiable outcome |
|---|---|---|
| [P04-S01](https://github.com/ndx-au/MoBlend/issues/15) · Declare the prism form | P03 passed | The shipped schema, validator and deterministic compiler agree for standalone and selected-shot inputs. Unsupported declarations fail before Blender launches. |
| [P04-S02](https://github.com/ndx-au/MoBlend/issues/16) · Deliver the editable cyan prism | P04-S01 | The shipped guide and example produce a framed cyan prism with two horizontal triangular ends and three vertical quad sides. A vertex edit survives saving and reopening the scene. |
| [P04-S03](https://github.com/ndx-au/MoBlend/issues/17) · Independently qualify P01 U02 | P04-S01, P04-S02 | A reviewer uses the extracted Linux amd64 package on Blender 5.3.0 and publishes the decisive checks and controls in MoBlend-tests. |

**Exit gate.** Require complete preview and 24-frame sequence output from the packaged example. Review frames 1, 12 and 24 for color, framing and legible prism shape. In the reopened scene require a connected, closed prism mesh with six vertices, nine edges, two triangular caps and three planar quad sides, then verify a saved vertex edit. S03 owns the decision, including contract and cylinder regression checks. A split side must fail topology even if it looks identical, a skewed prism must fail vertical alignment even with correct counts, and a wrong-color prism must fail the visual rubric.

**P04 passed on 2026-11-30.** Independent black-box qualification of the Linux amd64 package (`8b68b88`, archive SHA-256 `af4c2b75...`) on Blender 5.3.0 (`02f0899d78e3`) verified contract parity, deterministic compilation, modular shot & cylinder regression, cyan prism framing across frames 1/12/24, closed manifold `6v/9e/5f` topology, vertex-edit persistence, and all seven known-bad controls. [Independent qualification report and frames](https://github.com/ndx-au/MoBlend-tests/tree/df6acec/p04/results)

### P05 — Revise one shot in an existing project

**Entry and scope.** P04 passed. P01 measured authoring from an empty workspace. The PRD also asks whether an author can revise an existing composition at a measurable cost. Use six frozen multi-shot projects with a requested edit to one shot and at least one protected sibling. Run two briefs each for text, product presentation and charts through the qualified Linux amd64 package at `8b68b88` and Blender 5.3.0. Include transparent output and the editable prism across the six cases. [P01 authoring protocol](https://github.com/ndx-au/MoBlend-tests/blob/dc4863e/p01/protocol.md)

| Workslice | Depends on | Verifiable outcome |
|---|---|---|
| [P05-S01](https://github.com/ndx-au/MoBlend/issues/18) · Freeze briefs and preservation checks | P04 passed | Six baselines, allowed edit paths, visual rubrics and controls demonstrate that each requested change is achievable without affecting siblings. |
| [P05-S02](https://github.com/ndx-au/MoBlend/issues/19) · Run and measure revision tasks | P05-S01 | Six isolated author sessions produce replayable changes, first/final artifacts, preservation evidence and time, repair and token records, including failures. |
| [P05-S03](https://github.com/ndx-au/MoBlend/issues/20) · Independently score revisions | P05-S01, P05-S02 | An independent reviewer scores the images, replays the delivered projects and publishes the gate decision and measured costs in MoBlend-tests. |

**Exit gate.** At least five of six final submissions must deliver the requested visual change, preserve required target properties and produce a valid project, complete target sequence and reopenable scene within 12 minutes and two repairs per brief. All six final workspaces must preserve protected source and sibling canonical data, including cases that miss their target. Review sampled sibling renders against baseline. S03 owns the decision and must demonstrate that the checker rejects an unchanged target, an unauthorized edit and collateral sibling changes. Report first-pass acceptance, repairs, tokens and elapsed author time across the entire workload.

**P05 passed on 2026-11-30.** Independent black-box replay and visual scoring of the Linux amd64 package (`8b68b88`, archive SHA-256 `af4c2b75...`) on Blender 5.3.0 (`02f0899d78e3`) with `gpt-6.2-sol` (`medium`) delivered 6/6 final acceptances and 6/6 preserved workspaces (0 unauthorized edits, 0 sibling canonical compile diffs, 0 sibling pixel diffs) in 378.19s total author time (63.03s mean, 1,930,353 input / 1,790,208 cached input / 11,166 output tokens), with 7/7 decisive controls verified. [Independent gate report and comparison plate](https://github.com/ndx-au/MoBlend-tests/blob/2638c3f/p05/results/gate_report.md)

## M010 — Deliver and revise a finished welcome film

The [overhaul audit](docs/overhaul-audit.md) extends the PRD’s production-output and revision goals through a named movie and its storage handoff. P00–P05 supply the qualified Linux baseline. The welcome films add three external fixtures with different frame rates and a common lighting requirement. MoBlend-tests will freeze their declarations, expected frame ranges and visual rubrics before qualification. These phases retain offline Blender, editable source and the existing PNG workflow. Distributed scheduling and additional operating systems are outside this milestone.

### P06 — Trust the packaged render and its settings

**Entry.** P05 passed. Reproduce the audit’s CLI and qualification findings on the packaged baseline. Repair executable selection, strict frame and schema option parsing, effective preview-frame reporting and mode-specific artifact paths. Repair the packaging signing fixture and tighten CI checkout permissions. Add EEVEE selection alongside the existing Cycles default.

**Gate.** An independent reviewer runs preview and full render of the toy-plane welcome scene with the selected Blender executable. Verify effective engine and samples against Blender output, the manifest and the reopened scene. Verify default Cycles on an older declaration. Every advertised artifact must exist. Reproduce the old missing-executable fallback with a valid Blender on PATH, malformed frame acceptance, wrong schema and wrong manifest frame as failing controls. Exercise a signed positive package fixture and a rejected lightweight-tag fixture under the repository signing policy.

**Qualification fixture.** The frozen toy-plane welcome declaration has 240 frames at 24 fps and 1920×1080. Record native engine and sample choices separately from the authored fixture. [Frozen declaration](https://github.com/ndx-au/MoBlend-tests/blob/b2bc476450e51b02ce3144463817b9d0c9ec4e52/test_002/v2/scene.json)

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P06-S01](https://github.com/ndx-au/MoBlend/issues/21) · Make packaged CLI input and render provenance accurate | P05 passed | Correct executable precedence, frame and schema parsing, effective preview frame and artifact inventory. |
| [P06-S02](https://github.com/ndx-au/MoBlend/issues/22) · Support EEVEE and report effective render settings | P06-S01 | Carry declared engine and effective samples into Blender, the manifest and the saved scene. |
| [P06-S03](https://github.com/ndx-au/MoBlend/issues/23) · Qualify release packaging under signing policy and harden CI checkout | P05 passed | Verify signed release fixtures, lightweight-tag rejection, pinned Blender and read-only CI checkouts. |
| [P06-S04](https://github.com/ndx-au/MoBlend/issues/24) · Independently qualify the packaged welcome render | P06-S01, P06-S02, P06-S03 | Re-run the full HD welcome timeline and decisive controls on one independently tested package. |

**P06 passed on 2026-11-30.** Independent Linux amd64 qualification of `f1b932d` verified the 240-frame native EEVEE welcome render, selected Blender provenance, recovered archive metadata and signed packaging. [Pass 2 evidence](https://github.com/ndx-au/MoBlend-tests/blob/c8e3f0ea2940fb2e30c86710775433f48ac91554/p06/results/pass2/gate-report.md)

### P07 — Recover a long render and revise a segment

**Entry.** P06 passed. Add a render-specific time budget, durable frame progress and validated sequence reuse. Identify frames by render inputs, including scene, dependencies, pack, engine, settings and Blender build. Resume an interrupted job from a new process. Make reuse across an edit explicit and limited to frames proven unaffected.

**Gate.** On a frozen welcome cut, interrupt after a recorded frame, restart and finish with the expected sequence and a complete manifest. Make a bounded title edit, render the affected segment and compare the assembled sequence with a clean full reference on the same host. Verify reuse outside the segment using render records. A corrupt frame, changed shared setting or edit affecting an allegedly reusable frame must trigger regeneration or invalidate reuse. Skipping recovery on the interrupted sequence must fail completion.

**Qualification fixture.** Use the 240-frame 1080p welcome declaration, then edit the title material on frames 217–235 without changing the camera or pose. Compare all 240 decoded frames of the assembled edit against a clean full render on the same host. [Frozen declaration](https://github.com/ndx-au/MoBlend-tests/blob/b2bc476450e51b02ce3144463817b9d0c9ec4e52/test_002/v2/scene.json)

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P07-S01](https://github.com/ndx-au/MoBlend/issues/25) · Record durable render progress and job identity | P06-S01, P06-S02 | Expose the timeout and record complete frames under a stable job lock. |
| [P07-S02](https://github.com/ndx-au/MoBlend/issues/26) · Resume an interrupted sequence from a new process | P07-S01 | Revalidate job identity and per-frame evidence before reusing files. |
| [P07-S03](https://github.com/ndx-au/MoBlend/issues/27) · Reuse proven unchanged frames during a bounded title edit | P07-S01, P07-S02 | Assemble a fresh edited job with verified frame provenance and a clean full reference. |
| [P07-S04](https://github.com/ndx-au/MoBlend/issues/28) · Independently qualify render recovery and segment revision | P07-S01, P07-S02, P07-S03, P06-S04 | Repeat both real native render gates and seeded failure controls. |

**Gate passed.** The extracted snapshot at `dc6cf51` recovered an interrupted render with a verified 240-frame inventory. The bounded title edit rendered frames 217–235 and reused 221 frames. All 240 decoded frames matched an independent clean render. The corrupted-frame, identity, lock and seeded boundary controls behaved as expected. [Independent gate evidence](https://github.com/ndx-au/MoBlend-tests/blob/1275f9f62833c9a2b630eff8355cfdc49fdcf39b/p07/results/pass1/gate-report.md)

### P08 — Deliver the movie and account for project storage

**Entry.** P07 passed. Export a named, silent H.264 movie using optional local FFmpeg. Verify the complete stream before publishing it. At the end of **every video**, including agent workflows using an external encoder, report the absolute movie path, measured project and output roots, total allocated project space, the movie size, intermediate frame count and size, and estimated reclaimable space. Count shared files once. Identify any unmeasured locations. Ask whether the user wants to prune the listed intermediates and explain the effect on future segment edits.

**Prune workflow.** Provide a read-only inventory and candidate list in the CLI. Use a portable `moblend-prune` agent skill to present the list and obtain explicit approval for the specific video and files. Keep frames by default. Limit deletion to verified job-owned intermediates for that delivery. Keep the movie, declarations, editable scene, dependent assets and manifests. Protect active jobs, other cuts and user files. Recheck ownership and active use before applying the approved list. Report actual space recovered, remaining project size and frame availability, including after a partial cleanup or retry.

**Gate.** Independently deliver the three welcome films into one screenings directory and verify distinct names, silent 1080p video, ten-second duration and 240/200/120 decoded frames at 24/20/12 fps. Reject a missing input frame and a truncated movie. Review opening, transformation and title hold in the decoded exports. For each handoff, compare reported space with an independent filesystem inventory, including earlier jobs and shared files, and observe the prune question.

On disposable project copies exercise both answers and no reply. Retention must preserve the P07 segment-edit workflow. After approval, compare the removed paths with the approved list, measure the space delta, decode the movie and reopen the editable scene. A later export must identify or regenerate missing frames. Include an unrelated PNG, a symlink leading outside the project, and a job that becomes active after inventory. Each must survive pruning. Repeat a partially completed prune and verify the final inventory and byte report.

**Qualification fixture.** Use the three revised 1080p scenes at their original frame counts and rates. Compare handoff reports with a separate allocated-block inventory and exercise retention, approval and retries on disposable copies. [Frozen welcome corpus](https://github.com/ndx-au/MoBlend-tests/tree/b2bc476450e51b02ce3144463817b9d0c9ec4e52)

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P08-S01](https://github.com/ndx-au/MoBlend/issues/29) · Export a verified silent H.264 movie from a completed job | P07-S01, P07-S02 | Verify the source frames and decode the complete movie before atomic publication. |
| [P08-S02](https://github.com/ndx-au/MoBlend/issues/30) · Report allocated project storage for each video handoff | P07-S01, P08-S01 | Account for earlier jobs, shared files, the movie and its intermediates. |
| [P08-S03](https://github.com/ndx-au/MoBlend/issues/31) · Prune approved job-owned video intermediates | P07-S01, P07-S02, P08-S01, P08-S02 | Ship the keep-or-prune workflow, recheck a scoped plan under lock and report results. |
| [P08-S04](https://github.com/ndx-au/MoBlend/issues/32) · Independently qualify welcome-film delivery and storage hygiene | P07-S04, P08-S01, P08-S02, P08-S03 | Deliver all three decoded movies and exercise accounting, consent and scoped cleanup controls. |

**Passed.** Independent replay decoded all three ten-second welcome films and verified storage, consent, the pruned movie and editable scene, and the retained segment edit. [Independent gate report](https://github.com/ndx-au/MoBlend-tests/blob/efa3fd9e299bb996d31cdfae3b49a2a6b689aa2b/p08/results/pass1/gate-report.md)

### P09 — Qualify lighting and complex motion

**Entry.** P08 passed. Add one licensed catalogue HDRI with rotation and strength. Expose object and animation-track budgets in validation. Evaluate a bounded group pivot and repeated geometry on the existing eight-piece relay and 108-pylon wave before considering higher limits.

**Gate.** Reopen the delivered scene at a fresh path offline and verify the map still resolves. Compare diffuse illumination and reflective highlights at two rotations, with a missing map and flat world as controls. Review the six welcome cuts against their lighting brief. Compare track counts, edit effort and representative images against the frozen voxel baseline. An inert group pivot or incorrectly synchronized wave must fail the motion review. Record the baseline workload and GPU concurrency for timing claims.

**Qualification fixture.** Review lighting on the original and revised toy, block landscape and voxel cuts. Compare the grouped relay and repeated-block wave with the frozen revised voxel scene. [Frozen welcome corpus](https://github.com/ndx-au/MoBlend-tests/tree/b2bc476450e51b02ce3144463817b9d0c9ec4e52)

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P09-S01](https://github.com/ndx-au/MoBlend/issues/33) · Ship one licensed HDRI for offline scene lighting | None | Discover and select a pinned map, control lighting, and reopen after relocation. |
| [P09-S02](https://github.com/ndx-au/MoBlend/issues/34) · Expose object and animation-track budgets in validation | None | Report usage and caps through scene and project validation; test exact boundaries. |
| [P09-S03](https://github.com/ndx-au/MoBlend/issues/35) · Qualify the eight-piece relay with an editable group pivot | P09-S02 | Reduce relay tracks with a bounded group and measure motion against the frozen cut. |
| [P09-S04](https://github.com/ndx-au/MoBlend/issues/36) · Qualify the 108-pylon wave with a generic repeated-block asset | None | Replace nine chart workarounds with block banks and retain their geometry and timing. |
| [P09-S05](https://github.com/ndx-au/MoBlend/issues/37) · Independently qualify welcome lighting and voxel motion | P08-S04, P09-S01, P09-S02, P09-S03, P09-S04 | Review six cuts, offline reopen, budgets, motion controls and preservation evidence. |

**P09 passed on 2026-11-30.** Independent qualification on signed candidate `a520c33` used Blender 5.3.0 build `02f0899d78e3`. The reviewer confirmed offline packed HDRI, six sampled lighting decisions, resolved budgets, 960 world-position comparisons, 108 blocks with staggered peaks, and a fully decoded 120-frame combined sequence. The phase controls failed on flat/missing lighting, an incorrect budget, an inert pivot, a shortened bank and synchronized peaks. [Independent report and replay](https://github.com/ndx-au/MoBlend-tests/blob/ffc5c3910a0c2c514484ec2807ff2b2579ba79da/p09/results/pass1/gate-report.md)

## M011 — Deliver editable scenes made with local external assets

The four external-resource trials at `3d0875d` produced two accepted briefs (avocado and revised brick swatch), one partial result (stool discovery) and one failed preview (studio HDRI). The independent audit also reproduced a sequence failure and a false success in project-wide validation. These findings set the order below. The milestone qualifies local, hash-pinned sidecars on Linux amd64 and Blender 5.3.0. The bundled pack remains the starting scene. [Audit evidence and reproductions](.progress/milestone/M011.001.audit-external-resources.md)

Cases 008–011 are frozen in [MoBlend-tests at `04275f4`](https://github.com/ndx-au/MoBlend-tests/tree/04275f423bbd6925812872bebda74ebe2de08879), including declarations, sidecars, payload hashes, the acquisition script, baseline verdicts and visual controls. Each phase requires independent replay through one extracted package, with the candidate, fixture and Blender revisions recorded. Resume with P11-S02, then independently qualify P11 and replay the dependent gates on the repaired candidate. [Overhaul audit](docs/overhaul-audit.md)

### P10 — Render and resume a UUID-lit scene

**Entry and scope.** P09 passed. Case 011 validates, but preview fails while writing world metadata and full render fails while identifying the sequence. Carry the selected catalogue ID or UUID and verified digest through both paths, including resume and saved-world metadata. Preserve the failing stage, scene field and resource identity in job diagnostics.

**Gate.** Preview and render 011 unchanged. Compare the studio reflection and directional light against its flat-world control. Relocate the saved scene, remove access to the library, reopen and render frame 1. Verify packed image content against the sidecar digest and inspect rotation and strength. Interrupt a short multi-frame variant, resume and compare every decoded frame with a clean run on the same host. A changed HDR payload must fail hash verification, and a legitimately repinned replacement must invalidate prior-frame reuse. Repeat with the P09 catalogue world and a legacy flat world.

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P10-S01](https://github.com/ndx-au/MoBlend/issues/41) · Preview and reopen packed UUID environment lighting | P09-S05 | World identity and packed digest, studio and catalogue preview, offline reopen and binding diagnostics. |
| [P10-S02](https://github.com/ndx-au/MoBlend/issues/42) · Bind verified UUID environments to render and recovery | P10-S01 | Full render, identity, interrupted resume, decoded-frame equality and altered-payload controls. |
| [P10-S03](https://github.com/ndx-au/MoBlend/issues/43) · Independently qualify packaged UUID-lit scenes | P10-S01, P10-S02 | Extracted-archive replay of the complete phase gate and known-bad controls. |

**P10 passed on 2026-12-01.** The extracted Linux amd64 snapshot at `f5a259e` completed the studio preview and full render. Six scenes reopened offline and reproduced their first frames. The three interrupted jobs reused frame 1, rendered frames 2–6 and matched all 18 decoded reference frames. The reviewer also confirmed the packed-image, incomplete-sequence and changed-payload controls. [Independent gate report](https://github.com/ndx-au/MoBlend-tests/blob/e3729108d9828f9ce80b0b35ba352fd3cd1035ca/p10/results/pass1/gate-report.md)

### P11 — Author and validate the same bindings across CLI entry points

**Entry and scope.** P10 establishes a working world binding alongside object and material bindings. Align the exported scene, module, project and resource schemas, installed help and guide with the supported roles, formats and binding combinations. Show scene-to-sidecar and sidecar-to-payload paths, shared-library approval and offline execution. Route all-shot checks through resource resolution and validate every use of a UUID even when it appears in several fields.

**Gate.** A fresh author using only the package and prepared sidecars can select, declare and validate all three bindings. Run valid and malformed declarations against the exported schemas for syntax and the CLI for syntax and semantics. Compare selected-shot and all-shot results on the same project. The correct case 010 binding must pass both validators. A case variant, both spellings together and an unrelated property must fail both validators in standalone and applicable modular documents. A missing root, wrong-role UUID reused in two fields, damaged companion or unapproved external directory must fail at the relevant field or file before Blender. Passing an approved intact library must succeed in both modes. Relocation must preserve canonical compiled bytes.

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P11-S01](https://github.com/ndx-au/MoBlend/issues/44) · Validate every resource binding in selected-shot and all-shot workflows | P10-S03 | Selected/all-shot parity, per-use diagnostics, root approval and canonical relocation. |
| [P11-S02](https://github.com/ndx-au/MoBlend/issues/45) · Publish the complete installed resource authoring contract | P11-S01 | Four exported schemas, syntax parity, installed help and an offline guide. |
| [P11-S03](https://github.com/ndx-au/MoBlend/issues/46) · Independently qualify packaged resource authoring and validation | P11-S01, P11-S02 | Fresh-author exercise and independent package replay with known-bad controls. |

**P11 passed on 2026-12-07.** The signed `acfa43ce` package rejected case variants before Blender and passed the standalone and modular contract checks. A fresh author validated the prepared sidecars and delivered a preview that passed independent visual review. [Packaged replay and controls](https://github.com/ndx-au/MoBlend-tests/blob/4552c4ba32acb16ed1639b4452bdd9e84f96f81c/p11/results/acfa43ce/report.md)

### P12 — Deliver a textured swatch and reusable, editable models

**Entry and scope.** P11 qualifies the binding contract. Give the native two-unit plane a deterministic unit-square UV map. Document UV support for other targets and diagnose known incompatible assignments. Qualify named Blender datablocks and repeated GLB placements, including what happens when the imported model has several meshes.

**Gate.** Render case 010 with only the three brick maps and native geometry. Review mortar beside the plain control and inspect albedo color space, roughness and OpenGL normal links in the reopened scene. A disconnected normal map must fail even when the color image looks right. Retain the glTF swatch as an importer regression. Render 008 and 009 after relocating the saved scene without its source library. Check the stool finish and both placements, and verify intended shared geometry and independent transforms in Blender. A misspelled explicit datablock must fail. A two-mesh fixture must either place the entire supported hierarchy twice or give a documented unsupported-model diagnostic without publishing a completed partial scene.

**Historical dependency.** The mixed-case field finding on [P11-S02](https://github.com/ndx-au/MoBlend/issues/45) held the formal gate open after the initial P12 technical replay. P11-S03 has since passed on the signed candidate.

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P12-S01](https://github.com/ndx-au/MoBlend/issues/48) · Render and reopen a PBR swatch on a native plane | P11-S01 | Deterministic UVs, native 010 texture mapping and incompatible assignments. |
| [P12-S02](https://github.com/ndx-au/MoBlend/issues/49) · Resolve exact Blender datablocks and deliver portable native placements | P11-S01 | Exact datablock selection and portable editable stool placements. |
| [P12-S03](https://github.com/ndx-au/MoBlend/issues/50) · Qualify reusable GLB placement and multi-mesh import behavior | P11-S01 | Repeated avocado placements, bounded multi-mesh behavior and glTF swatch regression. |
| [P12-S04](https://github.com/ndx-au/MoBlend/issues/51) · Independently qualify packaged textured swatches and reusable models | P11-S03, P12-S01, P12-S02, P12-S03 | Extracted-package replay, offline relocation and known-bad controls. |

**P12 passed on 2026-12-07.** The `acfa43ce` package passed the independent material, placement, relocation and unsupported-model controls. [2026-12-01 technical replay](https://github.com/ndx-au/MoBlend-tests/blob/c3e7cb03095b862e94269ecdd1f6810853a41d8a/p12/results/pass1/gate-report.md) · [Integrated gate](https://github.com/ndx-au/MoBlend/issues/51#issuecomment-7479706821)

### P13 — Select and prepare a verified local library

**Entry and scope.** P11 defines the file roles used for preparation. Build root-scoped discovery on the graph inspector and keep directory enumeration for loose assets. Add explicit preparation from direct HTTPS per-file locations, including companions. Show the plan and byte total, verify size and hash before publishing a file, and preserve UUIDs and authored provenance on refresh. Keep network access confined to preparation.

**Gate.** One query rooted at the 008 pack returns the stool UUID, type, dimensions, origin, effective provider and license with the source of inherited values. Check a leaf override and a shared leaf under two pack contexts. Prepare all four trials from empty payload directories. Confirm each pinned file and count requests. A warm repeat must make zero requests. Interrupt a companion transfer and retry, then exercise a wrong digest, missing companion and disallowed destination on disposable copies. Only complete verified inputs may satisfy preparation. Validate, compile and render the prepared cases offline.

**Historical dependency.** The mixed-case field finding on [P11-S02](https://github.com/ndx-au/MoBlend/issues/45) held the formal gate open after the P13 preparation fixes were verified. P11-S03 has since passed on the signed candidate.

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P13-S01](https://github.com/ndx-au/MoBlend/issues/52) · Discover effective resource provenance in pack context | P11-S01 | Rooted case 008 discovery, provenance sources and loose index regression. |
| [P13-S02](https://github.com/ndx-au/MoBlend/issues/53) · Plan and prepare verified HTTPS payloads | P11-S01 | Explicit plan, cold acquisition, verified warm reuse and interrupted transfer. |
| [P13-S03](https://github.com/ndx-au/MoBlend/issues/54) · Refresh local resource metadata without replacing authored data | P11-S01 | Preserve UUIDs, authored provenance and existing graph references. |
| [P13-S04](https://github.com/ndx-au/MoBlend/issues/55) · Independently qualify packaged library preparation | P11-S03, P13-S01, P13-S02, P13-S03 | Extracted-package replay, seeded controls and offline renders. |

**P13 passed on 2026-12-07.** The `acfa43ce` package independently verified 12 cold payloads, zero warm transfers, four offline renders and the preparation and preservation controls. [2026-12-01 technical replay](https://github.com/ndx-au/MoBlend-tests/blob/9e2609023a2d5b651c146e6cd833f1343ca93239/p13/results/pass2/gate-report.md) · [Integrated gate](https://github.com/ndx-au/MoBlend/issues/55#issuecomment-7479708594)

### P14 — Independently replay and measure the external-asset workflow

**Entry and scope.** P10–P13 passed. Use the frozen briefs, package help and CLI-returned artifact paths to record acquisition, resolution, compile, Blender execution, manifest verification and visual review separately. Compare cold preparation and warm authoring against the same instrumented baseline, including failed runs.

**Gate.** An independent reviewer replays all four briefs twice in fresh job directories with zero manual job-path substitutions. Require four accepted visual briefs, successful relocation/reopen and complete manifests for successful renders. Classify the historical 011 world error from job evidence, identify the damaged 008 payload and rejected 010 library, and reject a visually flat swatch even if its manifest is complete. Publish time to first accepted preview (or failure), revisions, failed launches, source lookups, file and request counts, bytes transferred and stage durations with the pinned workload. The original trials supply outcomes and repair counts only. Any timing comparison needs a measured baseline.

**Historical dependency.** The [P11 mixed-case field finding](https://github.com/ndx-au/MoBlend/issues/45) previously held predecessor gates open while the instrumentation and technical replay proceeded. P11–P13 have since passed on the signed candidate.

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P14-S01](https://github.com/ndx-au/MoBlend/issues/56) · Instrument artifact-path replay for the four external resource cases | None | Public CLI artifact paths, isolated replay and stage records including failed jobs. |
| [P14-S02](https://github.com/ndx-au/MoBlend/issues/57) · Measure the historical cold and warm workflow baseline | P14-S01 | Historical extracted package, fixed workload, raw measurements and failure-aware baseline. |
| [P14-S03](https://github.com/ndx-au/MoBlend/issues/58) · Measure candidate workflows and exercise failure controls | P10-S03, P12-S01, P12-S02, P12-S03, P13-S02, P14-S01, P14-S02 | Comparable candidate records, offline relocation and resource and visual controls. |
| [P14-S04](https://github.com/ndx-au/MoBlend/issues/59) · Independently qualify and compare the packaged external asset workflow | P10-S03, P11-S03, P12-S04, P13-S04, P14-S01, P14-S02, P14-S03 | Two independent replays with all four briefs and the full gate decision. |

**Implementation evidence.** The repaired candidate completed all eight scripted previews and offline reopens. Four fresh candidate authors reached accepted visual previews. Two historical author cases ended before a backed visual acceptance. Formal P14 qualification remains with the independent reviewer. [Historical measurement](https://github.com/ndx-au/MoBlend-tests/blob/1b30498b95d04120732c46e0aa900d133d55a07f/p14/results/historical/baseline-report.md) · [Candidate measurement](https://github.com/ndx-au/MoBlend-tests/blob/64de47b91f747bbb324ec9f5e46111138e1b4ec4/p14/results/qualified-candidate/report.md)

**Independent pass 1.** All four candidate briefs completed and reopened offline in both conditions. The instrumented verifier accepted an unreadable header-only preview in an adverse control. P14-S01 reopened for F01 and the formal gate also retains its predecessor dependencies. [Independent report](https://github.com/ndx-au/MoBlend-tests/blob/04d892c79f02ec9c4345e759a2c4c6d07680c754/p14/results/pass1/gate-report.md)

**Independent pass 2.** The repaired verifier rejected the truncated PNG that passed in review 1. Both fresh candidate conditions passed visual review for all four briefs, and all eight relocated scenes reopened offline. Historical 011 retained its Blender world-setup failure. The reviewer reproduced all eight author records. The formal gate was still pending #46, #51 and #55 at that checkpoint. [Independent report](https://github.com/ndx-au/MoBlend-tests/blob/cde577a1faf67005ea9d94077c3f0061da238e16/p14/results/pass2/gate-report.md)

**P14 passed on 2026-12-07.** Independent replay of the `acfa43ce` and historical packages confirmed eight accepted candidate previews and relocations, the original historical Blender world failure and the decisive evidence controls. The original author observations were re-adjudicated without claiming new author timing measurements. [Integrated gate](https://github.com/ndx-au/MoBlend/issues/59#issuecomment-7479710464) · [Replay and measurement boundaries](https://github.com/ndx-au/MoBlend-tests/blob/0a2099d35ee23334a39d699eb0b59c68445834e6/qualification/acfa43c/gate-report.md)

## M012 — Qualify the next local Linux package

Deliver a package a fresh user can install and use through verified offline reopen. Retain bounded JSON, Go orchestration, the embedded starting pack and the existing Blender and FFmpeg boundaries. Use the [overhaul audit](docs/overhaul-audit.md) findings as the repair baseline.

### P15 — Make input failures prompt and actionable

**Entry and scope.** Start with the resource resolver established in P11-S01. Isolate input-boundary work from the existing P11 schema repair. Make resource definition reads fail promptly on non-regular files and make validate, compile and inspect reject unknown options, duplicate single-value options and missing values. Preserve documented argument ordering, selected-shot behavior, repeatable library approvals and regular-file reads. Document the approved local asset and download trust model for the shipped CLI. Record a controlled library change between resolution and Blender startup and characterize the resulting output or failure. Any change to payload staging requires measured disk and time impact on the prepared corpus. Managed services and new asset formats are outside this phase.

**Gate.** Through an extracted package, exercise valid regular sidecars and the current scene, project and resource entry points. A named pipe and directory must fail with a path-specific diagnostic before an external two-second watchdog expires. Run valid commands with options before and after the operand. Seed an unknown option, duplicate shot option and missing value and require nonzero exits before any work is performed. Independently replay these checks and document the late library-change observation and its scope.

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P15-S01](https://github.com/ndx-au/MoBlend/issues/60) · Reject non-regular resource definition inputs promptly | P11-S01 | Regular, FIFO and directory inputs through the resource and scene entry points. |
| [P15-S02](https://github.com/ndx-au/MoBlend/issues/61) · Reject malformed CLI options consistently | P11-S01 | Argument ordering, selected shots, repeatable library approval and early rejection of malformed options. |
| [P15-S03](https://github.com/ndx-au/MoBlend/issues/62) · Document resource trust and characterize a late library change | P11-S01 | Root approval, a controlled change after resolution and measured staging impact if staging changes. |
| [P15-S04](https://github.com/ndx-au/MoBlend/issues/63) · Independently qualify packaged input diagnostics and trust evidence | P15-S01, P15-S02, P15-S03 | Signed snapshot replay, intact controls and failures through the installed CLI. |

**P15 passed on 2026-12-07.** The signed `b88d0b3` Linux package rejected non-regular sidecars and malformed options promptly. The independently controlled late replacement reached Blender, confirming the documented assumption about mutable files inside approved roots. [Integrated gate](https://github.com/ndx-au/MoBlend/issues/63#issuecomment-7479892785) · [Package replay and controls](https://github.com/ndx-au/MoBlend-tests/blob/9d8c65018ad786399e9d992529f36417169f86a1/p15/results/b88d0b3/gate-report.md)

### P16 — Qualify the build and first use of the extracted package

**Entry and scope.** Patched-toolchain, packaging and documentation work can proceed independently. Integrated qualification requires P14 and P15. Adopt a supported patched Go toolchain for CI and Linux packaging and align source-build instructions. Capture Go, Blender and FFmpeg versions, scan the built CLI and verify signed packaging. Ship a small redistributable worked resource example and use CLI-returned paths through plan, validation, preview and offline reopen. Diagnose the queued trusted-runner job and verify eligible runner execution without moving untrusted changes onto privileged infrastructure. Project distribution terms require an owner decision. Publication requires separate authorization. This phase qualifies a candidate and records that decision as an external dependency.

**Gate.** Independently run hosted Go and trusted Linux qualification on the recorded candidate revision. In a fresh directory, verify archive checksums and provenance, use the packaged documentation to produce the resource example, decode the preview and reopen the scene with the library unavailable and network denied. Record binary scan findings and compare them with the audited Go 1.26.8 control. A package with a missing resource example, bad checksum, or wrong Blender selection must fail the respective check. Record release terms and asset notices before marking the candidate ready for publication.

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P16-S01](https://github.com/ndx-au/MoBlend/issues/64) · Pin a patched Go toolchain and verify build provenance | None | CI and release toolchain alignment, verified archive provenance and comparable binary scans. |
| [P16-S02](https://github.com/ndx-au/MoBlend/issues/65) · Ship a redistributable resource exercise | None | Fresh-directory authoring, PNG decode and offline reopen, with package fixture controls. |
| [P16-S03](https://github.com/ndx-au/MoBlend/issues/66) · Qualify trusted Linux runner eligibility and isolation | Runner administration | Confirm the eligible trusted lane, wrong Blender rejection and untrusted PR routing. |
| [P16-S04](https://github.com/ndx-au/MoBlend/issues/67) · Independently qualify the extracted release candidate | P14-S04, P15-S04, P16-S01–S03, owner distribution terms | Independently verify all package and CI controls on one signed candidate. |

**Local package evidence, 2026-12-07.** The signed `25e7aa2` snapshot rebuilt with identical checksums. The hosted Go job, pinned binary scan comparison, archive tamper controls and first-party resource exercise passed. The resource scene reopened after relocation with the source library unavailable and network isolated. The trusted job remains unassigned and distribution terms require an owner decision. [Package report](https://github.com/ndx-au/MoBlend-tests/blob/13624b3af3385027eb526520d33a52ec773318c64/p16/results/25e7aa2/report.md) · [Trusted runner issue](https://github.com/ndx-au/MoBlend/issues/66#issuecomment-7479836766)

### P17 — Measure production revision value against direct Blender

**Entry and scope.** P01 and P05 supply prior paired-authoring and sibling-preservation evidence. Freeze a broader repeatable set of production briefs and revision requests, including work outside the bounded contract. Prepare the rubric, fixtures and instrumented harness independently. The measured candidate requires P16 qualification. Use matched agent settings, repeated sessions and independent visual review. Record authoring and wall time, token use, repair count, visual acceptance, failure reasons and sibling changes. Model access and independent visual adjudication are explicit qualification dependencies. Use the results to decide which recurring production gaps justify investment.

**Gate.** Run the same frozen briefs and revision requests through MoBlend and direct Blender with at least two runs per brief and condition. Report all attempts and the measurement boundaries. Independently verify that the harness counts failed runs, rejects a complete but visually incorrect preview and detects a changed protected sibling. Report sample sizes and results without declaring a performance or cost improvement from incomplete evidence.

| Workslice | Depends on | Acceptance scope |
|---|---|---|
| [P17-S01](https://github.com/ndx-au/MoBlend/issues/68) · Freeze matched production revision briefs and rubrics | P01 and P05 evidence | Paired tasks, unsupported cases, visual thresholds and protected sibling expectations. |
| [P17-S02](https://github.com/ndx-au/MoBlend/issues/69) · Build replayable attempt accounting and revision controls | P17-S01 | Complete attempt traces and controls for failed work, visually incorrect output and sibling damage. |
| [P17-S03](https://github.com/ndx-au/MoBlend/issues/70) · Run and independently score matched trials | P16-S04, P17-S01, P17-S02, matched model and independent scoring access | Repeated production trials and failure-aware comparison against direct Blender. |

**Harness evidence, 2026-12-07.** Eight frozen cases produced 16 decoded baseline previews and a 56-attempt plan. A fresh reviewer verified that the attempt audit rejected absent or invalid command traces, unbound renders and unsupported dispositions without an independent review. The scripted controls retain the measured denominators. Live comparisons wait on P16. [Harness, fixture and independent checks](https://github.com/ndx-au/MoBlend-tests/blob/1e483164286763fd7710cf97453b4a863f525dea/p17/results/pass2/pass2-report.md)

## M013 — Iterate on a Blender shot from one JSON declaration

A user or agent can author native and optional Forma-generated geometry alongside camera, lighting and animation in one scene JSON file. They can inspect previews, revise that declaration and render the exact accepted revision offline. Existing modular projects can share geometry definitions and opt individual shots into the same workflow. The [audit and before-and-after replay](docs/overhaul-audit.md#hybrid-smoke-test) demonstrate the single-mesh handoff and motivate explicit iteration and a typed authoring contract. P18–P20 are defined at phase level. Compose their issues at phase entry.

### P18 — Review and revise from actual draft renders

**Entry and scope.** P16 qualifies the Linux package and P05 supplies shot revision and sibling-preservation evidence. Use the P17 fixtures where they cover the review criteria. Add an opt-in run through the existing selected-shot validation and preview workflow. Let the caller choose draft settings and frames, including start, a key pose and end for moving shots. Return CLI-reported image paths, a labeled contact sheet for multiple frames and a machine-readable record of the attempt, parent, shot, effective render settings, source and resolved dependency digests and decoded image digests.

The user or supervising agent inspects the images against the brief, records a verdict and proposed change, then accepts, revises the source or stops. A caller can run this sequence automatically within explicit attempt and time budgets. The caller supplies any vision model. A failed attempt retains the last reviewable candidate. Acceptance binds the exact reviewed declaration and resolved payloads to final rendering. Every preview and final render starts from the pristine pack in a new Blender process.

**Gate.** Through the extracted package, freeze six seeded defects covering placement, framing, lighting and key poses. Require independent visual acceptance within two review turns per defect with before-and-after images, a targeted JSON diff, an unchanged protected sibling and a final render from the accepted revision. Compare with a paired run without image feedback at the same model and budget. Record first-pass and final scores, wall time, token use and failed attempts. A deliberately uncorrected shot must fail visual review despite its complete manifest. A truncated PNG, a modified sibling and an acceptance recorded before a source or payload change must fail the respective evidence or delivery check. Replay an interrupted attempt and a budget stop while preserving the previous candidate.

### P19 — Declare optional Forma geometry in the scene schema

**Entry and scope.** P11 qualifies resource contract parity, P12 qualifies portable single-mesh GLB placement and P16 qualifies the Linux package. Reuse the existing resource boundary and start with the audit's box with a cylindrical through-hole. Add an optional, versioned geometry vocabulary to the scene declaration and applicable module and shot contracts. The same JSON can contain existing forms, first-party assets, prepared resources and objects referencing named generated geometry. A standalone author supplies only one JSON file.

- Start with typed box and cylinder primitives, placement of cutters by numeric transform, and an ordered Boolean difference operation. Define units, axes, origin, operation order and reference scope. Each geometry definition yields one placeable mesh. Build assemblies from separately named parts and ordinary MoBlend transforms, groups and animation. Blender owns final materials, lighting and rendering. Keep the first vocabulary small enough to qualify against a pinned Forma release.
- Go validates numeric ranges, operation and output budgets, exact keys, stable IDs, reference scope and allowed operations before a provider starts. Lower structured JSON to trusted Forma input deterministically and invoke a separately installed, pinned CLI with an argument vector. Exclude embedded Forma-Pipe, arbitrary expressions, raw Python, tool paths, shell commands and open-ended file loading from the schema.
- Generate only during explicit local preparation, extending the existing plan/prepare boundary. Publish verified, self-contained single-mesh GLBs and generated provenance together, keyed by canonical geometry, provider build and export options. Keep generated files disposable and reproducible. The author edits the JSON only. Preview and render consume verified prepared results and never start Forma or download it. Missing or stale geometry reports the owning JSON field and the preparation action. A geometry change invalidates its dependent shots. Camera, light or placement edits use the same verified geometry.

**Gate.** Independently use the installed schema, guide and CLI to validate, prepare and preview one file containing a built-in pedestal and a declared Forma part. Confirm a matching standalone and modular fixture, equivalent declarations lowering identically on the pinned toolchain, and a warm or relocated prepared run using the verified payload without invoking Forma. Inspect mesh dimensions, orientation and origin after Blender import and reopen the editable scene with the source GLB unavailable. Retain native-only and prepared-asset fixtures. Reject an unknown or miscapitalized operation, out-of-range dimension, missing reference and executable text before any provider or Blender launch. Reject a multipart or externally referenced GLB and stale digest before Blender. A missing or wrong Forma build must fail explicit preparation promptly. An interrupted preparation must leave the prior verified result available and require a clean retry for the changed recipe.

### P20 — Qualify the single-file hybrid revision workflow

**Entry and scope.** P18 and P19 pass. Pin the Linux package, Blender and Forma builds, representative briefs and scoring rubric. Use a dimensioned part, a Boolean part, a material/UV compatibility case and an animated assembly of separate meshes. Test a native-only brief through the same install. Widen the geometry vocabulary only when a supported brief demonstrates a need and the implementation can keep validation and lowering bounded.

**Gate.** An independent reviewer starts from a clean extracted package and the documented single-file workflow. Exercise a geometry revision and a separate shot-only revision in the same declaration. Confirm the geometry edit regenerates the intended part, the shot edit reuses verified GLB bytes and neither changes a protected shot. Accept the resulting previews only after reviewing images at the specified frames. Disable network access and remove the provider from execution after preparation, then render the accepted final shots and reopen their relocated editable scenes. Seed a wrong-unit or mirrored part, an unintended shared-geometry edit and a well-formed render from a superseded recipe. Require the corresponding geometry, sibling and acceptance checks to fail. Report the provider, import, Blender, review and retry timings, tokens and visual scores. Compare overlapping briefs with the P17 baseline under matched settings and report custom-geometry outcomes separately.

## Repository ownership

MoBlend owns the compiler, contract regression tests, public examples, packaging fixture and CI gates. MoBlend-tests owns frozen briefs, external CLI exercises, paired run records and independent review evidence. Pin both revisions in cross-repository results and link them from the owning MoBlend workslice. A product repair gets a new candidate revision and a fresh harness run.

Use the measured results to decide which catalogue or geometry operations to add and which platforms to qualify. The [historical backlog](.planning/BACKLOG.md) records other ideas.
