# F26 ideas: built, rejected, open

"Modeled" means computed from measured per-test costs, not run. Lane shares are of the DF64 Q2 qualification wall
(raw/costmap.tsv): authority-race 81.2%, authority 10.4%, root 4.7%, race native 3.7%.

## Built and measured here
- **Change-aware selection C1 (`f26q impact`).** Declaration-level dynamic coverage per process group plus static
  widening (types, vars, consts, methods, test code). Fails closed on init, initializers, non-Go inputs, new or
  unmapped tests, coverage-run failures and 63 opaque tests. Detection and cost on dev and frozen holdout mutants: README.
- **Plan-bound sharded receipts (`f26q plan|receipt|aggregate`).** One immutable plan, a durable receipt per shard,
  aggregate COMPLETE only with every shard once and identical source, toolchain, fixtures, inputs and env. Measured
  at the pin (raw/shard-demo): a shard cut at 120 s writes no receipt, the partial aggregate is INCOMPLETE, the
  resumed shard reuses 404 cached passes, the final aggregate is COMPLETE. 3-host wall ~240 s vs 540 s (modeled).
- **Failure triage (`code/triage.sh`, raw/flakes/registry.tsv).** Reruns each failure alone N times, classifies
  stable/flaky, takes a file:line signature from the t1run log and matches it against the flake registry.
- **Hook relevance (`f26q authsel`).** 1661 of 2274 hook-lane tests never act under the retire-all hook; they hold
  15.0% of authority-lane test seconds. Skipping them in the non-race hook lane saves ~1.6% of qualification wall
  (modeled). Corrected from an earlier draft: in authority-race the inert tests still need a race build, because
  the historical race-only failures FB02_PeerResponsesAreBounded (DF59) and P3 Repack GOGC=5 (DF64) are both
  inert. Moving them to a plain race lane saves nothing.

## Findings that change what qualification can certify
- **TestFB03_ConcurrentSinksLinearizable fails 19/60 at the pin in the hook lane, 0/20 without the hook, 6/20 at
  DF64** (raw/flakes/fb03-triage.txt). The G1 seam hides retired chunks from presence checks and reads but leaves
  their pack records indexed, and the hook retires outside maintenance passes, ignoring pass pins. Excluding
  maintMu holders lowers but does not remove it (27/140). It is a seam artifact, not a proven engine defect, but
  while it fails a third of the time the hook lane cannot certify maintenance changes. A faithful seam is a DF.

## Rejected with evidence
- **GORACE atexit_sleep_ms=0.** Saves 1.0 s per race binary exit, but the race lane is CPU-bound and helpers
  self-kill (raw/gorace.txt). Not worth TSAN's shutdown-race window.
- **Skipping hook-inert tests in the race lane.** See hook relevance above.

## Open, ranked by expected payoff
1. **Race relevance by goroutine count.** A test whose process never creates a goroutine of its own beyond the
   test runner cannot race. The probe (`/sched/goroutines-created`, RUN-line correction) reads 0 for single-
   goroutine tests and 55-136 for concurrent ones; its race-lane share is in README (modeled). Such tests could run
   once in the cheaper non-race hook lane. Needs a fail-closed rule for tests that become concurrent.
2. **Sampled crash matrices in routine race runs.** B10SpliceCrashMatrix and B8CrashMatrix hold 19.2% of
   authority-race test seconds (DF64). A seeded quarter of cells per routine run, full matrix at release, saves
   ~4900 test-s, ~1200 s of wall at 4 jobs (modeled), at a 4-run latency for a single-cell defect.
3. **Incremental reachability in the test hook.** Full `computeReachability` after every commit is 27.5% of
   hook-relevant CPU. A digest-keyed manifest memo (the DF48 markMemo seam) would make it proportional to change.
   Needs a production seam and an equivalence proof: a DF.
4. **Persisted covmap per qualified commit.** C1 needs a base map: one instrumented full run (728 s wall, 2791
   cpu-s), paid once per qualified commit and reused by every candidate until the next.
5. **Per-test coverage.** 369 groups for 2394 tests: batched sub-second tests share their batch's union and
   over-select. A -batch 0 cover run would sharpen the map at the cost of more process starts.
6. **Selection is narrow only off the core path.** 56% of declarations select at most 5% of root test seconds,
   but 18% select more than half, and the read path selects nearly everything. Change-aware selection helps leaf
   and feature edits; core edits still need the full lane.
