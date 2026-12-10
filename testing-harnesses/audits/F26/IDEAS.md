# F26 ideas: measured, built, rejected, open

Each line: what, the evidence, the state. "Modeled" means computed from measured per-test costs, not run.

## Built and measured here
- **Coverage-driven change selection (C1, `f26q impact`).** Declaration-level dynamic coverage per process group
  (`t1run -cover`, `ZEROS3_COVROOT`), static widening for types, vars, consts, methods and test code; fails closed on
  init, calling initializers, non-Go inputs, new or unmapped tests, coverage-run failures and 63 opaque (killer) tests.
  Selection on 16 single-function edits: 5–9% of root-lane CPU for most, 22–49% for widely executed code, 92% for
  core journal code (raw/holdout/selection-preview.txt). Detection: see README.
- **Plan-bound sharded receipts (`f26q plan|receipt|aggregate`).** LPT shards of an immutable source, a durable
  receipt per shard, aggregate COMPLETE only with every shard once, same source/toolchain/fixtures/inputs/env, every
  test passing or policy-skipped. Carrying base evidence needs a COMPLETE base aggregate in the same mode and an
  impact result whose selection equals what ran.
- **Hook relevance (`f26q authsel`, shadow hook).** 560 of 2274 hook-lane tests can act under the retire-all hook,
  but they hold 83% of its wall and 85% of its CPU: skipping inert tests saves ~15% of the hook lane (raw/authprobe).
- **Hook cost profile.** In the 613 hook-relevant tests the hook's retire path is 65% of test-process CPU time
  (wall inside the hook, an upper bound) and its full `computeReachability` per commit is 27.5% (raw/authprobe/timing.tsv).

## Rejected with evidence
- **GORACE atexit_sleep_ms=0.** 1.0 s per normal exit of a race test binary, but the production CLI is not race-built,
  helpers self-kill and the race lane is CPU-bound (raw/gorace.txt). Not worth TSAN's shutdown-race window.

## Open, ranked by expected payoff
1. **Incremental reachability for the test hook.** The hook recomputes full reachability after every commit
   (27.5% of hook-relevant CPU, more under race). A per-store memo of decoded manifests keyed by digest (the DF48
   `markMemo` seam already does this for online passes) would make each pass proportional to what changed. Needs a
   production seam (reachOpts.memo outside online passes) and its own equivalence proof: a DF, not an audit patch.
2. **Sampled crash matrices in the routine race lane.** TestB10SpliceCrashMatrix (3456 s) and TestB8CrashMatrix
   (2680 s) are 18% of the DF59 authority-race lane's 34676 test seconds; both are full products of points x
   occurrences. A seeded rotating sample (1/4 of cells per routine run, full matrix at release) saves ~4600 test
   seconds, about 1150 s of wall at 4 jobs, per routine race lane (modeled),
   at the price of a 4-run detection latency for a single-cell defect. Needs an explicit release/routine split.
3. **Persisted covmap per qualified commit.** C1 needs a coverage map at the base; building one costs a full
   instrumented run (728 s wall, 2791 cpu-s at the pin, about 1.3x a plain run). Building it as the root-qualify run
   itself is not allowed (-cover refuses -strict, instrumented binaries are not what ships), so it is a second run per
   qualified commit, paid once and amortized over every candidate until the next qualification.
4. **Per-test coverage instead of batch unions.** 369 coverage groups for 2394 tests: batched sub-second tests share
   their batch's union, which over-selects. A cover run with -batch 0 costs more process starts but sharpens the map.
5. **Hook-lane flake TestFB03_ConcurrentSinksLinearizable.** Failed once in the 613-test timing run at the pin
   ("chunk ... is not readable outside the retired packs"); DF59 measured 11/40 under load on both DF58 and DF59. A
   recurring hook-lane failure that a full lane passes by luck is a qualification hole; triage with code/triage.sh.
