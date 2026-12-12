# DF83 · Compression admission economics and optional-maintenance interference

**Baseline:** research/next 4074ce8c (DF80_DF81_INTEGRATED). Host: 4 vCPU, Go 1.27.0, no PMU. No format, codec, admission-threshold or explicit `-recompress` change.

## Cost map (raw/pass-default.jsonl, raw/prof-*.txt, raw/oracle.jsonl)
- Default pass, src 95 MB → 23.7 MB: 3.4 CPU-s = DEFLATE encode ≈50%, small-record pdEncoder ≈15%, syscalls 10%, readback-gate SHA-256 + inflate ≈19%; sampling 18 ms (≤91 ms on any family).
- Estimate vs actual physical output of an admit-all carry (contexts, framing), 54 raw packs, 8 families: 0 false admissions, 1 false rejection (a 2 MiB tail pack). Gain est/actual json 0.49/0.61 (records priced alone, carried with a context), mixed 0.68/0.57, bin 0.67/0.61, others within 0.02. A cheaper screen (Harnik core-set/entropy, early stopping) could save <3% of a pass; btrfs-style byte entropy misjudges `rep` (repeated high-entropy fragments, gain 0.33).
- **Small-record families paid ~3× CPU per MB** (json 104 vs src 34 ms/MB). In context packs every record was coded twice: alone, as the incumbent, and with the preset context.

## Changes (zeros3.go)
1. **Preset-first coding** (`packCompressor.encode`): in a pack that paid for a small-record context, the preset trial runs first. The record is coded alone only when that trial fails the 1/16 rule.
   - Over 59k records of json/src/mixed/vers, the alone coding was never shorter (raw/preset-trials.jsonl): the context only adds match candidates and both codings carry their own Huffman tables.
   - Choosing the context and pricing it are unchanged.
2. **Compress-only passes yield fan-out to foreground** (`fgGate.optionalFanout`, `packUsage.optional`, `packEncoding/packCompressor.fanout`).
   - The narrowing applies only when every doomed pack is a fully raw pack admitted for compression alone: no reclaim, placement or relayout. Reclamation is never narrowed.
   - Per staging window, a window that follows S3 activity is encoded by one worker in the stage goroutine, with no read-ahead goroutine. The readback gate is narrowed the same way.
   - Full fan-out returns after two quiet windows (hysteresis). Nothing sleeps, and no lock or epoch is held longer than the work needs.
   - The signal is the existing HTTP `fgGate` plus one counter. An embedded store without HTTP traffic runs as before.
   - Report: `optional_narrowed_windows`.

## Why fan-out, not pacing (raw/fg-arms-src.jsonl)
- On src, under a reader plus an 8 KiB PUT every 2 ms, the existing controls did little: `-background-yield adaptive` (it yields only at checkpoints) and duty 50% (PUT p99 3.4–4.2 ms).
- A one-worker pass restored idle tails. The tails come from encoder CPU contention, not from fsync sharing as DF72 assumed.
- Following SILK, optional work takes only spare capacity, the urgent class keeps full speed, and the controller has hysteresis rather than flat throttling.
- Book: §2.1/2.4 interleaved fresh processes, p99/p999 kept (no discarded samples), base/idle/serial controls each round; §13.1 pass CPU = process CPU − the idle arm's foreground CPU rate × wall.

## Evidence (interleaved fresh processes, medians; base = 4074ce8c + harness)
| family (reps) | PUT p99 ms: idle / base / DF83 / all-serial | GET p99 µs: base → DF83 | pass wall s under load | pass CPU s |
|---|---|---|---|---|
| src (4) | 1.7–2.0 / 4.14 / 2.63 / 2.66 | 332 → 265 | 1.32 → 2.51 | 2.95 → 2.68 |
| mixed (4) | 1.3 / 4.89 / 1.73 / 2.08 | 345 → 208 | 1.59 → 2.70 | 3.45 → 2.95 |
| logs, untuned (3) | 1.5 / 9.32 / 2.94 / 4.79 | 592 → 187 | 0.74 → 1.69 | ≈1.7 both |
| bin, untuned (3) | 6.1 / 27.9 / 7.6 / 9.6 | (few 10 MB GETs) | 1.30 → 3.11 | noisy |
| json (4; before the gate change) | 1.4 / 4.39 / 3.23 / 2.04 | 106 → 143 | 0.96 → 1.14 | 2.16 → 1.49 |

- Idle stores: DF83 vs base pass wall src 1.28 vs 1.31 s, mixed 1.55 vs 1.52 s (idle capacity still used); final bytes equal; a loaded pass drains in the same pass. Pass CPU above includes change 1.
- Preset-first, no load (raw/pass-ab-preset*.jsonl): physical bytes identical on all 7 families; pass CPU json −19%, mixed −11%, src −9%, vers −3%; logs/bin/rep unchanged (no context).

## Access economics (raw/reads.txt): heat-aware admission not built
- Uniform GETs over 92 MB, signed handler: src compressed p50 12→24 µs, +26 µs CPU/GET; json +2 µs. Zipf 1.1/1.4: +0.5–2.5 µs CPU, equal p50: the decoded chunk cache (32 MiB, repeat admission) already holds the hot set. The decode price falls on objects read too rarely to be hot, which pack-level heat (16–64 MiB segments) cannot separate; a heat map would add hot-path atomics for no saving.
- Restartable 16/64 KiB blocks for large records: +9%/+3% bytes, ×2.7 pass CPU, worse 4 KiB range p99. Rejected.

## Tradeoffs and limits
- Under load a compress-only pass takes 1.2–2.4× the wall time (savings land later); json keeps a gap to all-serial (context choice and selection still fan out); the signal is S3 requests only. DF72's 8 MiB quiet floor and in-memory decline cache unchanged (≤8 MiB raw per quiet store; ≤128 KiB resampled per incompressible pack per restart).

## Qualification
- New `zeros3_df83_test.go`: preset-first never longer than coding alone, staged pack verifies; fan-out policy and hysteresis; a compress-only pass under concurrent GET/PUT is narrowed, converges, reads exactly and verifies; a reclaim pass under load is not narrowed.
- Native and `ZEROS3_G1_RETIRE_ALL=1` lanes: DF83, DF72, DF47 and DF79DefaultPass all PASS. `-race` ×3 on the DF83 tests and DF72 CompressWhileServing: PASS.
- Broad maintenance/repack families (raw/focus-broad.txt): 589 pass, 90 env-gated skips. That run was on 64a31ea6, before the producer sums were regenerated; the 3 DF45 producer-sum failures were expected, and DF45 passes after regeneration.
- gofmt, vet and toc_check pass.

**Integrator (DF82):** regenerate rgProducerSums/rgProducerSource on the combined source ('O'/'P' change: plan caches invalidate once) and the source map (`srcmap.py`). DF82's liveSet/packUsage feed `maintSelectPacks`; only `maintScreenRaw` sets `packUsage.optional`, so a pack DF82 makes reclaimable stays urgent. Mixed-workload check: `code/fgab.sh mixed 3` + `code/summ.py`, `ZEROS3_DF83_PASS=src,json,mixed,rand` (TestDF83Pass), `ZEROS3_DF83_WORKLOADS=…` (TestDF83Oracle).
