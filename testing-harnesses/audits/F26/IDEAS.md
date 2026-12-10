# F26 ideas: built, rejected, open

"Modeled" means computed from measured per-test costs, not run. Lane shares are of the DF64 Q2 qualification wall
(raw/costmap.tsv): authority-race 81.2%, authority 10.4%, root 4.7%, race native 3.7%.

## Built and measured here
- **C1+ (`f26q impact -invariant ... -label-literals ...`), the best lever found.** C1 selects at least 539 tests
  (48% of root test seconds) on every edit, because the producer-identity pair rgEmbeddedSource/rgProducerSource
  changes with any source edit and 476 tests reach it through rgSourceVerified. The regeneration step keeps that
  pair's one observable (a bool) true, so C1+ drops the pair when both members change and still selects every test
  whose own code names it. Post hoc on holdout 1 it kept 30/30 detecting tests at 8-12% of root test seconds for 9 of
  15 mutants. Frozen at 3a7166746 and validated on a fresh holdout 2: 6 detected, 0 misses, 27.5% of the incumbent's
  test CPU, ~10x CPU and 5.6-6x wall on 7 off-core mutants (raw/holdout2). Plain C1 on the same heads: 54% vs 28%
  of root test seconds.
- **Change-aware selection C1 (`f26q impact`).** Declaration-level dynamic coverage per process group plus static
  widening (types, vars, consts, methods, test code). Fails closed on init, initializers, non-Go inputs, new or
  unmapped tests, coverage-run failures and 63 opaque tests. Zero misses on 12 frozen holdout mutants; 58% of the
  incumbent's test CPU (raw/holdout/detection.tsv).
- **Plan-bound sharded receipts (`f26q plan|receipt|aggregate`).** One immutable plan, a durable receipt per shard,
  aggregate COMPLETE only with every shard once and identical source, toolchain, fixtures, inputs and env. A shard
  cut at 120 s writes no receipt, the partial aggregate is INCOMPLETE, the resumed shard reuses 404 cached passes,
  the final aggregate is COMPLETE (raw/shard-demo). 3-host wall ~240 s vs 540 s (modeled).
- **Failure triage (`code/triage.sh`, raw/flakes/registry.tsv).** Reruns each failure alone N times, classifies
  stable/flaky, takes a file:line signature from the t1run log and matches it against the flake registry.
- **Hook relevance (`f26q authsel`) and the shadow lane.** 1661 of 2274 hook-lane tests never act under the
  retire-all hook; they hold 15.0% of authority-lane test seconds, ~1.6% of qualification wall if skipped in the
  non-race hook lane (modeled). A shadow counter run in the root lane agrees with the probe on 120 of 121
  single-process tests at no measurable cost (raw/lanes/lanes.txt). In authority-race the inert tests still need a
  race build: FB02_PeerResponsesAreBounded (DF59) and P3 Repack GOGC=5 (DF64) are both inert.

## Findings that change what qualification can certify
- **Real engine commits select everything.** DF61 and DF63 change shared test helpers, so 2301 and 2390 tests have
  changed test code (raw/hist). Change-aware selection pays off on leaf and feature edits between closes, not on a
  DF close itself. Narrowing "test code changed" to the helpers a test actually calls is the next step for it.
- **TestFB03_ConcurrentSinksLinearizable fails 19/60 at the pin in the hook lane, 0/20 without the hook, 6/20 at
  DF64** (raw/flakes/fb03-triage.txt). The G1 seam hides retired chunks from reads but leaves their pack records
  indexed, and retires outside maintenance passes. A seam artifact, but while it fails the hook lane cannot certify
  maintenance changes. A faithful seam is a DF.
- **6 of 12 holdout-1 mutants survive the whole root suite**: test gaps, by site in raw/holdout/MANIFEST.tsv.

## Rejected with evidence
- **Race relevance by goroutine count as a lane split.** Measured: 592 of 2026 race-lane tests are sequential
  (no goroutine of their own, no parallel pause), but they hold 3.5% of authority-race test seconds; ~2.9% of
  qualification wall (modeled). Kept as a probe (raw/race-relevance.tsv), not worth a lane rule.
- **Scratch on tmpfs.** 505.6 s vs 500.0 s A/A wall, inside A/A noise (aa1 629 s under load), and
  TestAuthorityPersistenceLossModel fails on it 10/10 (0/10 on ext4, raw/flakes/plm-b4-triage.txt).
- **GORACE atexit_sleep_ms=0.** Saves 1.0 s per race binary exit, but the race lane is CPU-bound and helpers
  self-kill (raw/gorace.txt). Not worth TSAN's shutdown-race window.
- **Skipping hook-inert tests in the race lane.** See hook relevance above.

## Open, ranked by expected payoff
1. **C1+ in routine root runs**, with the full lane kept at every DF close (where it selects everything anyway).
2. **Validate C1+ inside the hook lanes.** Authority and race savings are modeled only; one holdout run through
   the authority lane (about 20 min per mutant here) would turn the 9x model into a measurement.
3. **Sampled crash matrices in routine race runs.** B10SpliceCrashMatrix and B8CrashMatrix hold 19.2% of
   authority-race test seconds (DF64). A seeded quarter of cells per routine run, full matrix at release, saves
   ~1200 s of wall at 4 jobs (modeled), at a 4-run latency for a single-cell defect.
4. **Incremental reachability in the test hook.** Full `computeReachability` after every commit is 27.5% of
   hook-relevant CPU. A digest-keyed manifest memo would make it proportional to change. Needs a production seam
   and an equivalence proof: a DF.
5. **Persisted covmap per qualified commit.** C1 needs a base map: one instrumented full run (728 s wall, 2791
   cpu-s), paid once per qualified commit and reused by every candidate until the next.
6. **Per-test coverage.** 369 groups for 2394 tests: batched sub-second tests share their batch's union and
   over-select. A -batch 0 cover run would sharpen the map at the cost of more process starts.
