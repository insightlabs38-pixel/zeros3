# F11 findings in detail

Source for every finding: `e8e86c5` (research/next, DF27 close; engine = DF27-qualified `fcc250c`), Go 1.27.0, linux/amd64,
4 vCPU / 16 GiB container shared with the F12 audit. Kinds of evidence: **R** = reproduced by running the repository's
own code or tests, **S** = source/history inspection, **M** = mutation or overlay of test code in a detached worktree.
Rows are mirrored in `FINDINGS.tsv`. No CRITICAL or HIGH finding.

## F11-001 · MEDIUM · CONFIRMED (R) · the fast lane is most of the suite
- Invariant: `scripts/validate.sh fast` (= `t1run -mode normal -fast 1`) runs the tests recorded at <=1 s; documented ~30-60 s.
- Preconditions: any tree after 2026-11-19. `z4/t1/costs-normal.json` was last refreshed at 48d78c1 and knows 1317 of 2104
  tests; `-fast` *includes* tests with no recorded cost (t1run/main.go selection loop).
- Observed: committed costs select 1995 tests, 558.6 s wall (1891 s summed). Refreshed costs: 1817 tests, 60.3 s, 0 fail.
  181 tests only in the stale selection (raw/fast_lane.txt). Race costs (1320 entries) are equally stale (not re-measured).
- Impact/limits: developers either wait 9+ minutes for the "fast" check or skip it; no assurance is lost, time is. Costs
  were measured at 4 jobs on a shared host (inflated, therefore conservative for a 1 s cut).
- Counterevidence: none; the lane still finds failures, it is only slow.
- Fix/test: P1 (refreshed costs) + P2 (t1run counts unknown-cost tests, `-fast` refuses >10% unknown; test
  `TestFastRefusesMostlyUnknownCosts`). Refresh costs at each DF close from a full `-fresh -update-costs` run. DF: next batch.

## F11-002 · MEDIUM · CONFIRMED (R+S) · the format gate is red at the qualified heads
- Invariant: `gofmt -l . testing-harnesses` is empty (validate.sh stage_format; qualify step gofmt).
- Observed: `zeros3_fb12_records_test.go` is unformatted since cd4225c (2026-11-26) and at a4fdabf (DF22), 8356c54 (DF25)
  and e8e86c5; DF22 and DF25 receipts say "gofmt: clean"; DF26/DF27 disclose it (raw/gates_at_head.txt, raw/df22_resume.txt).
- Impact: every validate.sh lane and qualify.sh stop at the format stage before running a test; two receipts misstate it.
- Fix/test: P3 (gofmt only, no semantic change); receipts should paste the gofmt command output. DF: next batch.

## F11-003 · MEDIUM · CONFIRMED (R+S) · DF qualification is not reproducible from committed tooling
- Invariant: a batch's root-suite receipt can be re-run from the repository and shows which tests passed, skipped or stopped running.
- Observed: DF24-DF27 used an uncommitted partition runner (10 `split -n l/10` or round-robin partitions, 2 workers) and
  commit counts only; DF23 is non-verbose "ok" (disclosed); DF22 counts only. No allow-skip list is applied: the qualify
  list admits 29 of the 233 skips at e8e86c5; t1run `-allow-skip` with that list exits 1 on 204 skips (executed, 2.3 s on
  the cache). The last full qualify.sh PASS is bf3e82b (2026-11-19, 1320 tests); since then gofmt (F11-002), the race lane
  (F11-009) and the skip gate are red, so qualify.sh cannot pass as committed.
- Counterevidence: counts are consistent where checkable (DF22 2041 = listed, raw/df22_resume.txt; DF27 2104 = list here);
  DF20/DF21 committed full -v logs, and per-test status drift DF21 -> e8e86c5 is nil (raw/status_drift_*.txt).
- Fix: qualify batches with `t1run` (already per-test, resumable via its cache, evidence JSON with identity) and a committed
  env-gated-lane allow list; commit the evidence JSON (gz, ~120 KB) and diff per-test status against the previous batch.
  No patch: the allow list is an owner decision (which lab lanes are required). DF: next batch, process.

## F11-004 · LOW · CONFIRMED (R) · the b8bench lane no longer compiles
- `go vet -tags b8bench .`: `cmpOr redeclared` (zeros3_b8_bench_test.go vs zeros3_df22_bench_linux_test.go:528, since
  ed5629a). 12 of 13 tag lanes type-check (df15framing needs its DF15 patch by design) (raw/tag_lanes_vet.txt).
- Fix/test: P4 (use `cmp.Or`); add `go vet -tags <lane>` per lane to an extended lane. DF: next batch.

## F11-005 · LOW · CONFIRMED (M) · the DF24 plan-cache exclusion is load-bearing
- Invariant: excluding the plan cache from store-size assertions does not remove resource coverage.
- Observed (overlay printing what is skipped): TestB6JointSelection store 413,696 B + cache 307,200 B (13 files) vs twin
  700,416 B: counting the cache would fail the assertion; TestB7LazyRepCandidates writes 36 cache files / 738,398 B and no
  store file (raw/plancache_exclusion.txt).
- Counterevidence: the cache is budgeted and evicted (TestDF24PlanCacheEvict passes), ZEROS3_PLAN_CACHE=off exists, the
  DF24 receipt discloses the exclusion. Data-footprint assertions are intact; only the "whole directory" view is gone.
- Fix/test: add one assertion that the cache stays within its budget and a stated share of the store in these tests. DF24 follow-up.

## F11-006 · LOW · CONFIRMED (R) · short fuzz windows on FuzzXDeltaEnvelope mostly minimize
- Invariant: a 30-60 s qualification fuzz window executes inputs and reaches the current envelope modes.
- Observed (raw/fuzz_seeds.txt, 30 s, 4 workers, fresh cache): with Go's default minimization the first new input is
  minimized for the rest of the window and fuzzing pauses: 43 execs (base), 3,244 (P5 seeds). With
  `-fuzzminimizetime 1x`: 247,861 (base) and 213,155 (P5) execs. DF25 attributed its 6,695 execs in 60 s to the 60 KB
  seed; the seed is not the bottleneck. The seeds never reach the DF25 residual mode: P5 raises the decoder
  xdDecodeFrameWith seed coverage 46.4% -> 70.1% (incl. the xdModeResid branch); corpus after 30 s 161 -> 219.
- Counterevidence: FuzzDF25ResidualFrame fuzzes the residual frame directly (829,563 execs in DF25); the envelope parser
  itself is well exercised once minimization is bounded. Other fuzzers were not re-measured.
- Fix/test: P5 seeds (assertions unchanged) and `-fuzzminimizetime 1x` (or a few seconds) for short windows. DF: next batch.

## F11-007 · LOW · PROBABLE (S+R) · test seams are reset inline
- 185 non-blank package-level assignments outside defer/Cleanup in 115 functions (99 tests), e.g. `testJournalFault` set and
  reset inline in TestFB01WriterRollback (zeros3_fb01_recovery_test.go:523-525) and TestDF26InsufficientStorage
  (zeros3_df26_test.go:221-228). A t.Fatal between set and reset leaks the seam into later tests of the same process.
- Counterevidence: no t.Parallel anywhere; 1530 <=1 s tests pass in one process in shuffled order (seed 20261203,
  raw/shuffle.txt); t1run isolates each test in its own process. Impact only on failure, misattributing a later test.
- Fix: a helper that sets a seam and registers t.Cleanup. Opportunistic.

## F11-008 · LOW · PROBABLE (S) · the DF27 drain cap was widened for every build
- 224a317 lets df27Drain run up to 10x limit (20 min) while slices progress, in normal builds too; before, a normal build
  failed after 2 min. A scheduler that converges 10x slower would now pass outside -race. Normal run: 31.4 s (t1run).
- Fix/test: P6 keeps the stall detector, caps the total at limit outside -race and 10x limit under -race. Opportunistic.

## F11-009 · MEDIUM · CONFIRMED (R) · TestFB08NativeWireSelection fails under -race since it was added
- Observed: FAIL under -race at e8e86c5 and at d0f476c (DF21 close, pre-DF22): text-slow keeps raw format
  (selected_bytes == raw_bytes) and the test asserts an improvement; PASS without -race at both (raw/fb08_race.txt). Test
  added 1113d73 (2026-11-26), after the last qualify PASS, so qualify steps root_race/conventional_race have been red since.
- Counterevidence: DF22 and DF23 disclose it as pre-existing; no data race is reported; the engine choice is correct.
- Fix/test: P6 (`testRace` build-tagged constant; the improvement bound is skipped only in race builds, the race lane still
  exercises the path). DF: next batch.

## Historical checks that came out negative (DISPROVEN)
- F11-010: DF21 A0b repairs (de95662) did not weaken assertions: wire kinds 17/18 became assigned (test now also pins their
  numbers; "future kind" moved 17 -> 19), DF10/DF11 fixtures SKIP only when unprovisioned (SHA-pinned; a0b receipt shows
  them passing), RX14 builds the coherent watermark pair FB-J2 requires (lone-slot case still covered by
  TestFBJ2IncompleteWatermarkEvidence), B9 links with the pinned toolchain; zeros3.go changed only in source-map comments.
- F11-011: DF25/DF26 relaxations still guard: mutants M1 (residual ignores the ablation switch), M2 (EIO write no longer
  poisons the journal), M3 (failed rollback ignored) are each killed by the existing tests (raw/mutation/).
- F11-012: the DF22 resumed suite is complete by count: 1837 + 204 = 2041 = listed tests at a4fdabf (raw/df22_resume.txt).
