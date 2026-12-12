# DF79 · Correctness and regression repair

**Baseline:** `research/next` 6f3505b4 (DF77_COMPLETE, DF78_COMPLETE, DF77_DF78_INTEGRATED). Host: 4 vCPU guest, Go 1.27.0,
no PMU. Counts are fresh processes per run, interleaved where paired. Receipts are in `raw/`.

## Repairs
- **Q60-1 heap fault (engine, runtime workaround).** `TestP3_RepackCrashPointsWithPipelinedStaging` faulted 2/6 at GOGC=5.
  Green Tea GC hides the fault from `gccheckmark`, so the mark-time detector needs a `nogreenteagc` build. That build named the
  holder: repack's stack-passed `reachabilityResult` (0x1c8 B) at its FP, slot +0x88 = `ReferencedManifests`. While a panic
  unwinds, `scanstack` scans `_panic.fp/sp`. Those are `unsafe.Pointer` frame boundaries, and they resurrect the dead stack
  object at a frame start. The standalone `code/q60repro` faults 5/5 on go1.25.0, 1.26.12, 1.27.0 and 1.27.5, and 0/5 without
  a panic. Upstream go.dev/issue/82394 and 82917 are fixed for go1.28; the backports are unreleased. Repair: `repack`,
  `rebalance` and `summarizeTargets` take `*reachabilityResult`. A/B N=12: 5/12 → 0/12. Detector: 6/8 → 0/8. Both crash models,
  the panic phases and GC are unchanged; `TestQ60PanicFrameStackObject` pins the signatures.
- **FB03, native.** A maintenance carry that republishes a doomed pack byte-identically (same id) still dropped it. It now
  cancels that pack's removal (`packCarry.republished`), as `carryLivePacksOnce` already did. `TestDF79ReviveIntoIdenticalPack`
  failed 3/3 before the repair.
- **FB03, seam.** The retire-all hook retired chunks while maintenance held `maintMu`; production reclaims only inside
  maintenance. The hook now defers candidates while maintenance holds the lock. Hook lane: 17/40 at baseline, 9/40 with the
  native repair only, 3/40 with the seam repair only, 0/40 with both.
- **DF70 prefetch accounting (engine).** `prefetchPieces` probed the chunk cache, then left flight registration to the worker.
  Until the worker ran, the reader and later prefetch calls probed again and counted extra misses; reads were never duplicated.
  The flight is now registered before the probe, under `pmu`. Before: 6/30 failing, and 4/5 at GOMAXPROCS=1. After: 0/30 and
  8/8 (`TestDF79PrefetchFlightRegistered`). The harness now uses sorted keys, and `io.EOF` is the only accepted terminal error.
- **Harness lifecycles.** P1C `copyStoreLive` could copy a unit store while a segment sealed, producing an impossible state
  (`raw/p1c.txt`); it now retakes the copy. `TestB4InFlightPutAcrossPass` read `putDone` before PutObject returned (DF49); it now
  asserts the object is visible. Race + hook lane: 30/30 passed, 0 races.

## Authority-mode coverage (item 2)
- The 4 DF78 tests now run under retirement. Logical checks (exact GET, manifest) stay; the physical `casRead` check is split off
  for retired chunks, and a lane cleanup fails if no retired object was read. Retired objects read: 36, 5, 3 and 1.
- DF33, DF46, DF71Fences and 7 DF72 tests were rerun under retirement with the exemption disabled in a probe. Every failure was a
  physical or store-level assertion; no logical one failed (`raw/exemptions.txt`). Their exemptions stay unchanged.
  `TestDF79DefaultPassConvergesOnRetiredContent` restores the logical half: 67 retired chunks, convergence in 2 passes, idle,
  then verify.

## Findings without an engine change
- **DF47 / D71-K.** Explicit `repack -recompress` rewrites a coded pack holding a tried raw record on every run; it republishes
  the identical pack. A candidate that selected only fully raw packs fixed this, but it broke pinned explicit semantics
  (`TestDF20RepackMinBenefit`, `TestRepack_KeepUnchangedChecksReplacement`), so it was reverted. Default maintenance does not
  loop on the same store. `TestDF47PresetKeep`: 100/100, and 20/20 in the hook lane (`raw/df47.txt`).
- **Default paths (gen-2 journal, txn units, multipart prefix digest).** 78 focused tests × 3 passed in both lanes. No failure
  reproduced, so these paths got no repair (`raw/default-paths.txt`).

## Book (perf-book c880e39, ch. 2, 8, 13)
§2.1/2.4: nondeterminism comes from state, so results are counted as fresh interleaved processes with a pinned order and a
warmed cache, not single runs. §8.6: a prefetch helps only if its consumer finds it in flight. §13.6: the flight table is
shared and is touched once, under the lock the reader already takes.

## Validation (frozen tree)
See STATE.md.
