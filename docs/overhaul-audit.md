# Project Overhaul Audit — MoBlend

- **Audited UTC** 2026-11-30T08:58:30Z · **Revision** `915e881a5af68103f1a5c74bfedd616c40e2f95d` (`main`)
- **Viability verdict** — **Build & Invest**

## Executive critique

MoBlend lets a motion designer or coding agent author an editable Blender shot in bounded JSON, validate it offline and revise it without disturbing adjacent shots. Keep that contract. Fund one production outcome next: deliver a uniquely named, verified ten-second 1080p movie from an existing welcome declaration, with an editable scene and a record of the engine, inputs and frames that produced it.

The case for investment is revision safety and measured authoring time. On 12 supported briefs both workflows achieved visual acceptance, with essentially equal token use and 761 versus 1,032 seconds of authoring. In a separate six-project test all six edits preserved protected siblings. Those studies qualify particular workloads. The welcome films expose a different cost: an operator had to select EEVEE, manage rendering and encode the result outside MoBlend. Movie export extends the current PNG-based product scope. [Paired study](https://github.com/ndx-au/MoBlend-tests/tree/dc4863e/p01/results) · [Revision study](https://github.com/ndx-au/MoBlend-tests/blob/2638c3f/p05/results/gate_report.md) · [Current requirements](../PRD.md)

## Required fixes (prioritized)

| Priority | Evidence at the audited revision | Repair and acceptance check |
|---|---|---|
| Major | The package gate selects Blender with `--blender` at `scripts/qualify-linux-amd64.sh:35–39`. Doctor consumes the flag, while `cmd/blendctl/main.go:414` constructs render options without it. With Blender on PATH, `blendctl render testdata/compile/title_render_tiny.json --blender /nonexistent/blender` produced two frames and a complete manifest. | Honor the explicit executable throughout doctor, preview and render. With a valid fallback installed, the missing explicit executable must fail. Assert the successful manifest identifies the selected executable and build. |
| Major | A default preview of the same fixture rendered its start frame (1) but reported frame 0. Python resolves the default at `internal/resources/templates/apply_scene.py:471`; Go serializes the original option at `internal/runner/apply.go:166–167`. | Resolve the effective frame once. Test omission with a non-1 start and an explicit selection, checking both the manifest and the visible pose. |
| Major | A successful full render returned a `png` path to a nonexistent preview. `internal/runner/apply.go:121` assigns it in both modes. The returned frame paths existed. | Emit only produced artifacts in successful machine output. Stat every advertised path in preview and sequence integration tests. |
| Minor | `preview … --frame 1junk` succeeded as frame 1. `schema project --json` returned the scene schema while `schema project` returned the project schema. See `cmd/blendctl/main.go:48–55,406–412`. | Parse flags per subcommand, require a whole integer, reject unknown options and test the schema kind with and without the JSON switch. |
| Major for signing-policy qualification | The test fixture explicitly disables signing and creates a lightweight tag at `scripts/test-release-linux-amd64.sh:30`. This conflicts with the required agent tag policy, even in a temporary repository. | Supply a prebuilt negative fixture or test the tag-type predicate against fixture objects. Exercise the real positive path with a verified signed tag. |
| Minor | The host job at `.github/workflows/ci.yml:7–12` uses the checkout action with its default credential persistence and no explicit token permissions. No audited step needs to push. | Set read-only contents permission and disable credential persistence for checkout. Preserve the external-PR restriction on the privileged job. |

### Diagnostic evidence

Linux amd64, Go 1.26.8, Blender 5.3.0. Built `go build -o <tmp>/blendctl ./cmd/blendctl`, ran `gofmt -l .`, `go vet ./...` and `go test -count=1 -json ./...` with temporary build/config directories. Build and vet passed without warnings, gofmt listed no files, and 182 named tests/subtests passed, including real Blender integration. No named tests skipped. The diag and spec packages have no standalone tests. A separate `go test -race -count=1 ./...` passed. One ordinary suite run does not establish a flake rate. The module declares no third-party Go dependencies. No vulnerability scanner was installed or run.

Built a snapshot with `scripts/release-linux-amd64.sh --snapshot --out <tmp>/release`, extracted it and exercised its two-frame render and scene reopen. The dirty suffix reflects workflow documentation changes. The release fixture was inspected separately because it creates an unsigned tag. All 19 mapped issues (#2–20) were closed in the live issue inventory. P05 is the last integrated gate; this audit does not extend its qualification.

All three local v2 declarations passed the audited CLI's validation. Against the three distinct screenings copies, `ffprobe -v error -count_frames -show_entries stream=codec_name,width,height,r_frame_rate,nb_read_frames,duration` returned one H.264 stream each, 1920×1080, 10 seconds, with 240/200/120 decoded frames at 24/20/12 fps. The field report attributes all three finals to external Blender and FFmpeg; each native manifest covers a preview. Its 560 image comparisons and visual verdicts are prior harness evidence. The HD renders and visual scoring were not repeated. The supplied report is local and untracked in the sibling checkout, SHA-256 `fd59d57b36ba9a3a1c58cb940c3cd824f126a6d6787dd98ab2d5484c3c0fa976`. Case evidence lives under `MoBlend-tests/test_002..004/v2/RESULT.md`.

## Viability & external ecosystem research

| Alternative | Fit, maintenance and switching cost | Decision |
|---|---|---|
| Direct Blender via MCP | Local editable scenes and much broader Blender control. A GPL-3.0 community implementation showed upstream activity on Nov 29. Agent/model hosting determines prompt privacy. Replacing MoBlend would require recreating its bounded authoring contract and sibling-preservation checks. | Keep direct Blender for unsupported briefs and as a measured baseline. [Community integration](https://github.com/ahujasid/mcp-for-blender) |
| Blender Studio Flamenco | GPL, self-hosted manager and workers. Its download page lists stable 3.9.3 and a 3.10 beta. A built-in job consumes a blend file, chunks frames and can produce an FFmpeg preview movie. It fits downstream of compilation but adds deployment and asset-path coordination. | Adopt if multiple workers become necessary. Use its chunk-and-assemble approach as a reference for single-host recovery. [Downloads](https://flamenco.blender.org/download/) · [Built-in jobs](https://flamenco.blender.org/usage/job-types/builtin/) |
| FFmpeg | Mature local image-sequence and movie tooling, with an active upstream and a working 8.0.1 installation on the test host. Codec availability and redistribution terms depend on the build. Integration can keep validated PNGs and invoke an optional installed binary. | Wrap it for export. Set input FPS explicitly, decode the result and atomically publish the named movie. [Sequence formats](https://ffmpeg.org/ffmpeg-formats.html#image2) · [Licensing](https://ffmpeg.org/legal.html) |
| Remotion | React compositions and a maintained renderer with local and hosted options. Commercial use can involve company licensing and usage reporting. Migration would rewrite existing scenes and add a separate route to editable Blender deliverables. | Consider for browser-native video briefs. The current corpus already has valuable Blender assets and editable declarations. [Project](https://github.com/remotion-dev/remotion) · [Licensing API](https://www.remotion.dev/docs/licensing) |

## Capability & quality gaps

1. **Render identity and recovery.** Engine and device are hard-coded in both the Blender template (lines 299–301) and manifest writer (`internal/runner/manifest.go:45–48`). The five-minute runner deadline and unique new-job directory (`internal/runner/apply.go:41–52`) leave no supported resume route. All three external HD runs exceeded five minutes. Preserve Cycles defaults, add effective EEVEE settings and a render-specific budget, then checkpoint validated frames against scene, pack, renderer build and settings. Publish progress durably. Preserve isolated environments, argument vectors and full PNG decoding.
2. **Delivery and provenance.** The PNG manifest already checks every sequence member. Add a distinct export result for a named silent movie. Verify count, dimensions, duration and decode before publication. Record the absolute deliverable path separately from native-render status and artistic verdict. Choose distribution terms before public packaging, as required by [release guidance](RELEASING.md).
3. **Environment lighting.** All six welcome cuts missed the HDRI requirement. The scene contract exposes a flat world color (`internal/spec/types.go:40`). Start with one licensed, identifiable, offline-resolvable map, rotation and strength. Check a reflective and a diffuse subject under two rotations and reopen the delivered scene on a fresh path.
4. **Complex motion.** Every welcome scene used the 32-object allowance. The voxel revision achieved 108 pylons with nine chart instances but spent 52 of 64 tracks. Expose budget use first. Evaluate bounded group pivots and repeated geometry on the eight-piece relay before expanding limits. [Current limits](../internal/spec/types.go)
5. **Qualification and ownership.** Deterministic compilation, fresh processes and sibling-preservation tests already justify the architecture. Effective render settings cross Go and Python independently. Make the resolved settings one contract, retain actual runtime observations, and test them through the packaged binary. Reserve engine-speed and token-saving claims for paired measurements.

## Low-hanging fruit (highest ROI first)

1. **Small, CLI and runner.** Fix the ignored executable, preview frame and phantom path together with the two-frame controls above. Every later acceptance run depends on trustworthy output.
2. **Small, author handoff.** Standardize distinct movie basenames and copyable absolute paths in one screenings directory. The harness has already demonstrated this resolves viewer confusion.
3. **Small, render operations.** Expose a positive render timeout with a documented default and include the job directory in startup feedback. This lets operators budget long jobs before resume support lands.
4. **Small, authoring.** Report object and track usage together in validation JSON. Verify the voxel declaration reports 32/32 and 52/64.

## Proposed upgrade themes (for roadmap planning)

- **Trust the packaged render.** Repair CLI/manifest provenance, qualify selected-engine preview, full render and reopened scene on one frozen welcome cut. Use a mismatched executable and mismatched saved engine as controls.
- **Finish a production delivery.** Interrupt a known job, resume in a new process, change its scene to invalidate reuse, and reject a missing frame and truncated export. Deliver all three distinct movies through the CLI. Review opening, transformation and settled title from decoded output. Fix GPU concurrency and report queue time separately for any timing comparison.
- **Meet the visual brief.** Qualify one offline HDRI across all six compositions, then compare group and repeat controls against the current voxel timing and images. Keep this visual gate distinct from successful delivery.
