# DF96 · Shared memory, cache and resource architecture (pair-1 contributor)

**Baseline:** research/next 2cb714ae5 (DF94_COMPLETE), the same as DF95. Frozen engine 5ebf9e222 (zeros3.go blob 4f35ccbc).
Host: 4 vCPU, 15 GiB, cgroup v1, Go 1.27.0, no PMU. Lab: code/zeros3_df96lab_test.go.txt (tag `df96lab`), with code/run1.sh
and code/abfinal.sh (a fresh process and a fresh store copy per run). The workload is open-loop serving reads
(headServed + openServedReader, Zipf 1.1, 70% whole objects, 30% 64 KiB ranges, latency from intended arrival) next to
optimize, deep verify or maintenance. Families are DF53 npm dev (25 keys) and held-out holdout (339 keys, 107 MB), plus
kubmix (holdout + 6×49 MiB kubectl). Reading notes are in code/literature.md.

## Cost map (raw/cost-map.md, raw/heap-profiles.txt, raw/sweeps-baseline.txt)
- About 20 consumers. Only 5 read GOMEMLIMIT: verify budget, verify wide bodies, planning sources, rgWinPool and the authority CLI.
- **Interference is CPU, not pollution.** During optimize, foreground p99 went 1.4 → 21 ms. It was the same with the chunk
  cache at 0, 32 or 128 MiB.
- **Duplicate residency.** Optimize churned the 32 MiB serving chunk cache: 2.9k admissions, 2.4k evictions, throttle 2.
  At peak, ~86% of the cache was clones made by the optimizer's own `manifestBytes` loads. Those objects were already held
  whole in the planning-source cache, and planning authCtx pieces were held twice too.
  - At 32 MiB the clones gave the optimizer no CPU back (cc 0 vs 32: 56.8 vs 57.5 s). Only 4× the RAM returned ~10%.
- **Under a memory limit, optimize is GC-bound.** Live heap stays at ~470-520 MB at any parallelism, and written bytes are
  identical in every arm:

  | GOMEMLIMIT | optimize CPU-s | GC CPU-s |
  |---|---|---|
  | none | 54 | 3 |
  | 512 MiB | 72 | n/m |
  | 384 MiB | 160 | 59 (1215 cycles) |
  | 256 MiB | 262 | n/m |

  - The live floor at 384 MiB: warm-block trial programs 136-210 MB (uncharged; see the DF95 note), sources 104-152 MB,
    index builds 64-104 MB, chunk-cache clones 31 MB.
- **Allocation churn.** The pass allocates 18.5 GB. `rgPlanCache.put` built a new flate writer per entry: 3.5 GB (19%).

## Retained changes (zeros3.go)
1. **C1: background readers probe the chunk cache and never fill it.**
   - `openObjectReaderFor/openServedReaderFor/authOpenServedFor/openFallbackReaderFor/newStreamReaderFor(..., bg)`.
   - `authCtx.probeOnly` and `newAuthBgCtx`.
   - Used by `manifestBytes` (all callers are optimizer, rebase, migration or derive-base), `manifestReaderAt` (planning,
     rep/splice/canon builds), layoutDelta, tryZN7, zn7DerivesQuant and the publication feature probe `authRecordFeatures`.
   - They still take cached chunks: hits are free. They record no doorkeeper sightings.
   - Serving, verify and proofs are unchanged. Every verification check stays on every read.
2. **C2: plan-cache entries are compressed with pooled flate writers** (xdFlateGet/Put). The bytes are identical to a fresh writer's.
- Plan-cache producer sums D/E/O/P/R/S were regenerated (cached entries miss once). The source map was regenerated (55/55, 40/40).

## Results (raw/abfinal.tsv, -summary.txt: interleaved base / final / A-A base, 3 reps, medians)
| cell | CPU-s base → final [A/A] | wall s | GC cycles | peak total MB | other |
|---|---|---|---|---|---|
| holdout optimize, 384 MiB limit | 157.6 → **125.1 (−21%)** [157.8] | 54.6 → 45.2 | 1267 → 979 | 598 → 557 | GC CPU 60.0 → 45.7 s |
| holdout optimize, no limit | 48.1 → 48.9 [48.8] | 24.8 → 24.9 | 124 → 94 | 1072 → 973 (−9%) | admits 1823 → 1 |
| holdout optimize + 200 req/s fg | 50.4 → 49.5 [47.8] | 25.4 → 24.6 | 92 → 71 | 1097 → 1026 | fg p99 20.0 → 20.1 [19.8]; post-pass fg misses 187 → **101** [173]; evictions 2559 → 2 |
| dev optimize, no limit | 21.0 → 20.0 [20.7] | 10.8 → 10.4 | 76 → 61 | 622 → 620 | |

Written bytes are identical in every run. Effects by change:
- C2 alone (raw/ab3): GC cycles −28%, and −9% CPU at the 384 MiB limit.
- C1 on top of C2 (raw/ab4): −16% CPU at the limit, peak −36 MB.
- C1 alone without a limit (raw/ab2, 5 reps + A/A): optimizer +3.6% CPU. It loses its self-hits on re-loaded sources; in the
  final cell that is inside A/A spread. That is the accepted trade-off: the foreground and limited runs gain more.

## Rejected / negative (measured)
- **C3: background whole loads read serially instead of taking pipelined-stream slots** (raw/ab5, kubmix, 2 reps). Large-GET
  latency showed no consistent gain (33-71 samples, direction mixed). Slot contention is rare because optimize is encode-bound. Reverted.
- **Limit-following serving caches** (chunk/manifest/ns-page sized from GOMEMLIMIT): with C1 the chunk cache holds 67 KB during
  optimize, and F31 saw the manifest cache under 2.4 MiB. The ~470 MB floor is pass working set, so shrinking caches cannot
  take the pass under the limit. Not built.
- **Admission policy changes** (TinyLFU sketch, ARC ghosts, size/cost-aware admission): the foreground set fit (hit rate 0.90
  alone). The harm came from request class, not estimator quality (code/literature.md).
- **Deep verify's purge of serving caches**: re-warm costs ~300 manifest and ~240 chunk re-reads, a few ms (IDEAS 2).
- **F31 lending ledger, CPU governor and PSI shrink**: not re-built. F31's negatives stand, and no DF96 change uses PSI.

## Interface notes for DF95 (integrator; no shared interface was changed)
- DF96 touches no rgEval, search or objective code. layoutDelta changed only its authCtx constructor (newAuthBgCtx), and
  manifestReaderAt/initAuthBody changed only cache admission. DF95's diff touches none of the DF96 hunks, except
  `rgProducerSums`: regenerate it from the combined source.
- Measured for DF95's domain, not changed here. warmPass keeps `rgPreEst{est, ops}` and `tri` programs as full dwDcoreOp
  (56 B/op), and no budget charges them (rgPredictBytes counts only compacted loc>0 trials). That is 136-210 MB of a ~470 MB
  live floor, which is what makes optimize GC-bound under GOMEMLIMIT. Compacting them (rgCompact, 16 B/op) or charging them
  would bound it.

## Qualification (contributor focused lanes, frozen 5ebf9e222)
- zeros3_df96_test.go covers: background loads probe-only and still hitting, serving admission kept, optimize leaving the
  cache empty, a probe-only context never sighting at the door, and pooled plan-cache bytes equal to a fresh writer's.
  Mutants were killed: probeOnly unset, and manifestBytes bg=false.
- Focused native regression over the changed paths (198 tests: DF24/28/30/32/42/43/45/50/53/54/70/79/81/84/87/88/94/96, B6/B7,
  P2/P8, F7, FB03, codec, DF19/27): 185 pass, 13 skip, 0 fail (raw/regression-focus.txt, selection alongside).
- Targeted race on DF96 + DF54: clean (raw/race-df96.txt). gofmt, vet and toc_check pass.
- validate.sh lanes are DF95's, on the combined tree. Not run, by policy: authority-race, broad race, root.
