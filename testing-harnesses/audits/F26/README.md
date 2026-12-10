# F26: qualification architecture

Verdict: **TBD**
Engine pin DF63 close ed7845db (root-qualified). DF64 3089901d closed 7 min after the claim and is now both the
latest closed and the latest fully qualified engine (STATE.md). Host: 4 vCPU Xeon @2.30GHz, 15 GiB, no PMU.
Rules were pre-registered before any holdout existed (raw/prereg.json, 6 amendments, each with its commit).

## Where qualification time goes (raw/costmap.tsv, DF64 Q2)
- authority-race 9421 s wall, **81.2%** of the qualification wall; authority 10.4%; root 4.7%; race native 3.7%.
- Two crash matrices (B10SpliceCrashMatrix, B8CrashMatrix) are 19.2% of authority-race test seconds.
- The root lane is the cheap part: A/A at the pin 629 s wall, 2087 process CPU-s, 2394 tests, 0 failures.

## What was built (code/, patches/)
- `f26q impact` (C1): declaration-level change selection from per-process-group `-cover` maps plus static
  widening; fails closed on init, initializers, non-Go inputs, new or unmapped tests, failed cover runs and 63
  opaque tests. Off-by-default options added after holdout 1 (`-invariant`, `-label-literals`, C1+).
- `f26q plan|receipt|aggregate`: plan-bound shard receipts. `code/triage.sh` + raw/flakes/registry.tsv.
- `t1run` v6 (patches/t1run-f26.patch): `-cover`, GORACE and scratch filesystem in the cache identity, 3 tests.
  Engine test patch (patches/engine-tests-f26.patch): 19 test files, no production file. Both apply at the pin.
- Runner and selector tests pass: t1run `go test` ok, f26q `go test` ok (incl. TestImpactInvariantPair).

## Detection (raw/holdout, raw/dev, code/eval-mutant.sh, code/detect-report.py)
TBD table

## Speedups, measured vs modeled
TBD

## Findings for the engine and its harness
- FB03_ConcurrentSinksLinearizable fails 19/60 in the hook lane at the pin, 0/20 without the hook, 6/20 at DF64.
  Cause: the G1 seam hides retired chunks from reads while their pack records stay indexed, and retires outside
  maintenance passes. A seam artifact, but the hook lane cannot certify maintenance changes while it fails.
- The Go runtime "found bad pointer in Go heap" fault (registry Q60-1, seen under race GOGC=5 in DF59/DF64) now
  appears in a plain normal-mode run of TestP3_RepackCrashPointsWithPipelinedStaging (DF60 cover run, dev F24M5).
- 6 of 12 holdout-1 mutants survive the whole root suite (raw/holdout/results): test gaps, listed by site.
- Disposable evaluation copies need the engine's git history: without it a history-dependent test skips and the
  strict gate counts the skip as a detection (amendment 5).

## Limits and what is left
TBD
