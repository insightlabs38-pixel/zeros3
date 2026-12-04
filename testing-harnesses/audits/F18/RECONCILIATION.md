# F18 reconciliation

## Baselines
- **Primary source pin `48f26a3`** (DF31 close, DF31_EFFECTIVE; tested engine `ce93ff3`, no `.go`/`go.mod` change
  between them; `zeros3.go` sha256 `ee47a34d...`, 134,734 lines). Newest closed development batch at claim.
- research/next at claim `ca15d64` (Q1 active): Q1 touches only `testing-harnesses/harness/t1run`, no engine source,
  so 48f26a3 is also the newest engine. Main `2ac9cab` (unchanged; checked at claim and close).
- Toolchain: root go.mod `go 1.27.0`; the go command downloaded go1.27.0 itself in this fresh container (as F17 saw).
- Host: 4 vCPU Intel Xeon @ 2.30 GHz (SHA-NI, AVX-512), 15 GiB, ext4 on virtio, shared cloud VM. Timings are one
  process at a time unless stated.

## What F14 and F15-F17 settled, and what is still open
| area | status at 48f26a3 | source |
|---|---|---|
| Remote collect liveness (F14-001 CRITICAL, F8-001) | fixed (DF27/DF28); F8-006/007 fixed in DF31 | DF28, DF31 |
| Store-copy safety of remote-tier stores (F8-002 HIGH) | open (docs only at DF27; DF29-DF31 did not change it; rechecked below) | F14, DF31 ledger |
| Cold codec context: dictionary selection (F15-001), size (F15-004), assignment (F17-001) | measured, patches/prototypes in audit dirs, not integrated | F15, F17 |
| Per-version metadata (~850 B/object) for small objects (F16-001) | measured, OT-1 prototype; staged program proposed, not integrated | F16 |
| Retention/lifetime coupling of deltas (F17-003..005) | measured, workload-specific; HOLD | F17 |
| XD LZRC frames (F9-003), windowed deltas >32 MiB (F9-005) | integrated DF29, DF30 | DF29, DF30 |
| Online placement / remote compaction (F8-004/005) | integrated DF31 | DF31 |
| **Cold whole-store optimize CPU** | **open: "largest system gap", ~100x restic backup CPU for 35% fewer bytes (DF28); DF29-DF31 did not work on it; no F batch studied it at the algorithm level** | DF28 handoff 1; F10-007; F12 |
| Delta read tail after maintenance (whole p99 15 -> 70-83 ms) | open (DF28 handoff 2) | DF28 |
| Cache residency, cross-tier placement, remote latency in the joint objective | not studied (F17 "not studied") | F17 |

## Classification of prior results used here
- Supported: DF28 system lane (store 71.6 MB vs restic 110.4 MB; optimize 141-191 s wall, 289-408 CPU-s for 346 MB);
  F10 cold optimize without plan cache 264 CPU-s for 73 MB (retain-all lifecycle); DF24/DF28 plan cache only helps
  later passes. F15-F17 codec-context results are orthogonal to this question (cold codec after the plan).
- Unresolved: why the first pass costs that much (DF28 names indexing, matching, encoding, proving without a split);
  whether the optimizer's extra bytes need that work.
- Still true: DF28's "planning is single-threaded". The ~3.4 cores `top` showed during the dev CLI run were Go
  garbage-collection workers; with the CLI's soft memory limit lifted the same plan takes 50 s wall for 54-64 CPU-s
  (about 1.2 cores). (An earlier draft of this file called the DF28 statement obsolete; that was wrong.)
- Reinterpreted: DF28's system-lane optimize CPU (289-408 CPU-s, "about 100 times restic") was measured through the
  `authority optimize` CLI, which sets GOGC=25 and a 192 MiB soft heap limit (`-max-memory-mib`). F10 noted that
  limit sits below the optimizer's heap but did not run the CLI path (F10 LEDGER, Memory). On F18's dev workload
  most of that CPU is collection at the limit, not planning work (Profile below).
- Not repeated: codec choice (F9, F15, DF23, DF29), dictionary context (F15, F17), metadata layout (F16).

## Strongest measured bottlenecks (this batch's receipts)
Dev workload (154.8 MB logical, 2,502 objects), `authority optimize -apply` at CLI defaults, then gc, repack
-recompress, compact, gc, verify -deep (raw/engine-dev.jsonl, raw/matrix-gc.jsonl, raw/prof-dev-default.pprof):

| configuration | optimize wall | optimize CPU | peak RSS (MiB) | plan | store after maintenance |
|---|---:|---:|---:|---|---:|
| CDC only (no optimize) | - | - | - | - | 67.46 MB |
| CLI default (GOGC=25, 192 MiB soft limit) | 129 s | 374 CPU-s | 584 | 39 changes | 43.78 MB (+25.8 MB plan cache) |
| GOGC=25, no soft limit | 51 s | 64 CPU-s | 730 | identical | 43.78 MB |
| GOGC=100, no soft limit | 50 s | 54 CPU-s | 1,092 | identical | 43.78 MB |

Profile of the default run: runtime.gcDrain 226 s and sweeping 34 s of 380 s sampled; the engine's own path is 124 s
(candidate generation 88 s: trial encodes 55 s, of it payload compression 45 s, matcher 19 s, index builds 8 s;
apply 30 s: re-encode of the chosen programs 25 s, warm verify 8 s; solver and local search 8 s). The optimizer
reports a 377 MiB heap, about twice the soft limit, so the collector runs continuously at its CPU cap.

Units: peak RSS is `ru_maxrss` in MiB (earlier checkpoints printed the KiB count as "MB"); heap sizes from pprof and
gctrace are in MiB as those tools print them ("MB"); store sizes are bytes (MB = 10^6 B).

## Research questions chosen
1. **Track A (principal): work-efficient exact representation selection.** H-A: the engine's first-pass optimize CPU
   buys most of its byte reduction with a small fraction of its work; one base per object chosen from a constant-size
   sketch and one encode with the engine's own delta encoder reaches >= 90% of the optimizer's byte reduction at
   <= 10% of its CPU. Competing explanation H-A': the bytes need the trial encodes over several candidates, multi-base
   programs and the graph search, so a one-pass planner loses much of the gain. Discriminating tests: CPU profile
   decomposition; a planner that uses the optimizer's own final bases with one encode (separates search from
   encoding); sketch-chosen bases; external controls (zstd patch-from, xdelta3, restic-like CDC+zstd); frozen holdout.
2. **Track B: write-time, newest-anchored representation** (an alternative to store-then-optimize): encode at ingest,
   keep the newest version of a key as plain CDC chunks and older versions as deltas against a newer one. Predicts:
   latest-version reads never replay a delta; oldest-first retention never strands a base (F17-003); costs one
   re-encode per new version. Tested with the track A prototype; compared with forward chains and the engine.
   Correction (04:10Z): the first prediction is not a difference. The engine's default `-order newest` already keeps
   each key's newest version in CDC (`nd.newest`), so latest reads replay no delta after offline optimize either;
   what Track B changes is when the work is done and which version each older version is encoded against.
3. Recheck of the open HIGH (F8-002) at 48f26a3 if the F8 harness runs unchanged.

## Rejected as redundant here
Another codec or dictionary study (F15/F17 own it); OT-1 metadata layout (F16); parallelizing the existing
optimizer (DF28 handoff, engineering, Claude's queue); plan-cache economics (F10, DF28).

## Outcome against the prior record (after the frozen holdout)
- DF28's "optimize ~100x restic's backup CPU": on F18's holdout (192 MB) the CLI default is 343.6 CPU-s vs restic's
  2.6 CPU-s backup (~134x), and 5.8x of it is the soft limit: with F18-001 it is 63.1 CPU-s (~25x) for the identical
  store, 0.73x restic's bytes (H-1/H-2 PASS). The remaining planning work is still ~25x a CDC backup.
- H-A (one cheap base per object keeps >= 90% of the reduction) is refuted on both splits (63-82%).
- F17-005 (oracle beats the default on jquery/vue by 1-3%) and F18-004 (search keeps a worse plan on esb-elf) are not
  generalized by the holdout's H-7 (0 of 4 families). The holdout's own gap is in discovery (F18-010): the newest
  version of a key, a forced root under `-order newest`, is never offered to a hub version.
- After the second holdout (rules frozen before fetch, for mechanisms built after holdout 1): offering the forced root
  is confirmed (R2-3 PASS, R2-1 PASS); the level-start search is not (R2-2 FAIL; it helps 2 of 12 version families).
  F17-005's oracle gains and F18-004 remain instances of a real but rare search defect, not a general loss.
- F18-009's "root compressor headroom" is narrowed: the root's cost is mostly coding each CDC chunk on its own
  (1.13x zstd on 64 KiB blocks vs 1.41x on whole files), which bears on F15/F17's dictionary work ([D2], [D12]): a
  pack dictionary is shared context, a chained root record would be sequential context.
- F8-001 and F14-001 are fixed at 48f26a3; F8-002 still reproduces (F18-006).
