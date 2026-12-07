# Phase Fix Ledger — P17

- **Phase** P17 · Measure production revision value against direct Blender
- **Review** Pass 2, 2026-12-07
- **Product tested** Signed Linux snapshot `25e7aa2b9558b04d95dd3cca29e8a1eda41b3b60`
- **Harness reviewed** Frozen `replay.py` SHA-256 `dddd4c3038770ac14fa0509071166d8ef956fdda38d46eba71058c2b7d1513f5` and `scripted_controls.py` SHA-256 `12e9d036c4b57aadb66a3c632b09bb7a5e24d0d8bd30af34fb4d1fa0785721a1`
- **Verdict** Harness controls passed. Integrated evaluation pending.
- **Full-auto repair passes used** 1 of 2

## Verified fixed

- [x] **F01** · **Major** · [P17-S02](https://github.com/ndx-au/MoBlend/issues/69)
  - Run the scripted controls with the qualified extracted CLI and pinned Blender. In a passing delivered record, replace its command trace with `[]`, then repeat with an argument vector containing `null`. Run `p17/replay.py audit` against the modified records.
  - Each modified case returned exit 0 and still counted as accepted. The independently exercised missing author time failed and the restored unchanged record passed.
  - The repair requires a concrete execution trace, links requested frames to successful commands and requires an independent disposition bound to the trace and reason when a request is unsupported.
  - The fresh reviewer rejected all ten shipped negative controls and eight independently mutated command or review receipts. Each arm retained six planned attempts. Restored records passed.

## Gate state

[Pass 1 reproduction](https://github.com/ndx-au/MoBlend-tests/blob/1e483164286763fd7710cf97453b4a863f525dea/p17/results/pass1/pass1-report.md) · [Signed harness and independent pass 2](https://github.com/ndx-au/MoBlend-tests/blob/1e483164286763fd7710cf97453b4a863f525dea/p17/results/pass2/pass2-report.md)

| Slice | Issue | Result |
|---|---|---|
| P17-S01 | [#68](https://github.com/ndx-au/MoBlend/issues/68) | Independent fixture preparation passed. Eight frozen cases, 16 full-decoded baseline previews and 56 planned attempts. |
| P17-S02 | [#69](https://github.com/ndx-au/MoBlend/issues/69) | F01 independently verified fixed. |
| P17-S03 | [#70](https://github.com/ndx-au/MoBlend/issues/70) | Blocked pending P16 qualified package and live matched evaluation. |
