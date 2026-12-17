# DF79 · Correctness and regression repair

**Baseline:** `research/next` 6f3505b4 (DF77_COMPLETE, DF78_COMPLETE, DF77_DF78_INTEGRATED). Host: 4 vCPU guest, Go 1.27.0,
no PMU. Counts are fresh processes per run, interleaved where paired. Receipts are in `raw/`.

## Repairs
- **Q60-1 heap fault (engine, runtime workaround).** `TestP3_RepackCrashPointsWithPipelinedStaging` faulted 2/6 at GOGC=5. A
  `nogreenteagc` + `gccheckmark` build (Green Tea hides it) named the holder: repack's stack-passed `reachabilityResult` at its
  FP (+0x88 `ReferencedManifests`), resurrected while a panic unwinds through `_panic.fp/sp` (unsafe.Pointer frame bounds).
  `code/q60repro` faults 5/5 on go1.25.0–1.27.5, 0/5 without a panic (go.dev/issue/82394, 82917: fixed for go1.28 only).
  Repair: `repack`, `rebalance`, `summarizeTargets` take `*reachabilityResult`. A/B N=12 5/12 → 0/12; detector 6/8 → 0/8.
  Crash models, panic phases and GC unchanged; `TestQ60PanicFrameStackObject` pins the signatures.
- **FB03, native.** A maintenance carry that republishes a doomed pack byte-identically (same id) still dropped it. It now
  cancels that pack's removal (`packCarry.republished`), as `carryLivePacksOnce` already did. `TestDF79ReviveIntoIdenticalPack`
  failed 3/3 before the repair.
- **FB03, seam.** The retire-all hook retired chunks during a pass, and production reclaims only inside an epoch. A new
  qualification seam, `maintEpochHook` (nil in production; fires when `maintBegin` starts and when the epoch ends), lets the
  hook defer its candidates while an epoch is open. An epoch starts only once a retirement in progress has finished. The hook
  lane failed 17/40 at baseline, 9/40 with the native repair only and 3/40 with the seam repair only. With both: 0/40.
- **DF70 prefetch accounting (engine).** `prefetchPieces` left flight registration to the worker, so until it ran the reader
  and later prefetches re-probed and counted extra misses (no duplicate read). Now registered before the probe, under `pmu`:
  6/30 → 0/30, GOMAXPROCS=1 4/5 → 0/8 (`TestDF79PrefetchFlightRegistered`); harness: sorted keys, only `io.EOF` ends a read.
- **Harness lifecycles.** P1C `copyStoreLive` could copy a unit store while a segment sealed, producing an impossible state
  (`raw/p1c.txt`); it now retakes the copy. `TestB4InFlightPutAcrossPass` read `putDone` before PutObject returned (DF49); it now
  asserts the object is visible. Race + hook lane: 30/30 passed, 0 races.

## Authority-mode coverage (item 2)
- The 4 DF78 tests now run under retirement. Logical checks (exact GET, manifest) stay; the physical `casRead` check is split off
  for retired chunks, and a lane cleanup fails if no retired object was read. Retired objects read: 36, 5, 3 and 1.
- DF33, DF46, DF71Fences and 7 DF72 tests were rerun under retirement with the exemption disabled in a probe. Every failure was a
  physical or store-level assertion; no logical one failed (`raw/exemptions.txt`). Their exemptions stay unchanged.
  `TestDF79DefaultPassConvergesOnRetiredContent` restores the logical half: 67 retired chunks, 2 passes, idle, verify.

## Findings without an engine change
- **DF47 / D71-K.** Explicit `repack -recompress` republishes a coded pack holding a tried raw record, identical, every run.
  Selecting only fully raw packs fixed it but broke pinned explicit semantics (`TestDF20RepackMinBenefit`, KeepUnchanged
  mixed-unchanged), so it was reverted. Default maintenance does not loop; `TestDF47PresetKeep` 100/100, hook 20/20.
- **Default paths (gen-2 journal, txn units, multipart prefix digest).** 78 focused tests × 3 pass in both lanes; nothing to
  repair (`raw/default-paths.txt`).

## Book (perf-book c880e39, ch. 2, 8, 13)
§2.1/2.4: counts over fresh interleaved processes, pinned order, warmed cache. §8.6: a prefetch helps only if its consumer
finds it in flight. §13.6: the shared flight table is touched once, under the lock the reader already takes.

## Validation (`raw/validation.txt`)
On 500dcad3e: `fast` PASS (1900 pass, 0 failing). Affected regression of 231 tests: PASS (200 pass, 31 env-gated skips).
`authority` FAILED once, on TestB4CrashCutsRecover. The first seam repair had made the hook take `maintMu`, so a commit made
the pass report "another pass is running" (6/6 with the old seam). The epoch seam above replaced it. Only the affected cases
were retested: 95 tests (B4, FB03, DF39/48/49/72/78/79), native and hook, 0 failures; B4CrashCuts 0/6, FB03 0/40;
targeted `-race` found 0 races.
