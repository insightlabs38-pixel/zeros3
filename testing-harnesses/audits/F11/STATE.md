# F11 — Testing architecture, qualification integrity and development efficiency · STATE

- State: **closed: LIMITED** (claimed 2026-12-03T07:12:41Z, closed 2026-12-03T08:05:22Z); lease released
- Run token: `f209d3130ecc67e36ac4bb58de656660`
- Lease-until: released at close
- Audit branch base: `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close, set by the branch creator)
- Audited source (primary): `e8e86c5` (DF27 close on research/next; engine zeros3.go identical to DF27 qualified `fcc250c`, tests include the post-qualification fix `224a317`)
- research/next at close: `0a1e815` (DF28 active, adds only DF28/LEDGER.md; e8e86c5 is still the latest closed source; no overlap with patches/)
- main at claim: `2ac9caba60cc050a595cefef7b791aa718803c0e` (not touched)

## Completed
- Read 00_CAMPAIGN_START.md and F11_TESTING_QUALIFICATION.md in full; verified DF26 terminal close (6e24966) is an ancestor of origin/research/next and DF27 closed at e8e86c5.

- Test inventory at e8e86c5: `go test -c` cold 42 s wall / 105 CPU-s; 2104 listed (2049 Test + 55 Fuzz, 52 Benchmark, 0 Example) = DF27 receipt count (raw/test_list_e8e86c5.txt).
- 72 Test + 1 Fuzz sit behind 13 build tags and never run in the root suite or any script; `go vet -tags` per lane (raw/tag_lanes_vet.txt): b8bench no longer compiles since DF22 ed5629a (`cmpOr` redeclared), df15framing needs its DF15 patch by design, the other 11 lanes type-check.
- Historical test edits DF21..DF27 screened with code/funcdiff (AST diff of every root *_test.go function, raw/testdiff/DF2x.tsv): modified tests per batch DF21 6, DF22 0, DF23 1, DF24 0 (2 helpers), DF25 9 (8 tag-gated bench lanes + TestDF16DefaultEnvelopeUnchanged), DF26 1, DF27 0 (plus the in-batch post-qualification fix 224a317). All diffs read by hand.
- Global-state screen (code/seams, raw/seams.tsv): no t.Parallel anywhere in the root suite; 795 assignments to package-level variables from tests, 203 t.Setenv; in-process parallelism is unsafe, process-level partitioning is the safe axis.
- Full root suite once through the repository's own runner (t1run -mode normal -fresh -update-costs, 4 jobs, 07:17-07:29Z, nothing else heavy running): 2104 selected, 1871 pass, 233 skip, 0 fail (= DF27 receipt); 731 s wall, summed per-test wall 2974 s, CPU 2278 s; top 10 tests = 39% of summed wall, the 1817 tests <=1 s sum to 246 s (raw/t1_summary.txt, raw/t1_per_test.tsv, raw/t1-normal-e8e86c5.json.gz, measured costs raw/costs-normal-measured-e8e86c5.json).
- Committed cost DB knows 1317 of 2104 tests; `validate.sh fast` (t1run -fast 1) therefore selects 1995 tests (1937 s summed wall) instead of 1817 (246 s).
- Per-test status drift from the DF20 and DF21 full logs to this run: DF21 turned 3 fixture-less DF10/DF11 failures into skips and fixed 3 failures; DF21 -> e8e86c5 no test changed status, none removed, 75 added (18 env-gated skips) (raw/status_drift_df20_df21_e8e86c5.txt).
- Fast lane measured (raw/fast_lane.txt): committed costs 1995 selected, 558.6 s wall, 0 fail; refreshed costs 1817 selected, 60.3 s wall, 0 fail (documented 30-60 s).
- Gates at head (raw/gates_at_head.txt): gofmt red at e8e86c5 (zeros3_fb12_records_test.go since cd4225c); allow-skip gate executed via t1run -allow-skip against the cached run: exit 1, 204 of 233 skips not allow-listed; no committed DF partition runner exists.
- DF24 plan-cache exclusion (overlay, raw/plancache_exclusion.txt): counting cache bytes would fail TestB6JointSelection (720,896 >= 700,416); exclusion is load-bearing, cache stays bounded by TestDF24PlanCacheEvict.
- Mutation checks of relaxed assertions (raw/mutation/): M1 residual ignores ablation killed by TestDF16DefaultEnvelopeUnchanged; M2 EIO not poisoning journal killed; M3 rollback-cleanliness ignored killed.
- TestFB08NativeWireSelection under -race fails at e8e86c5 and at d0f476c (DF21 baseline); passes without race at both; test postdates the last qualify PASS (bf3e82b).

- DF22 resumed run complete by count: 1837 + 204 = 2041 = listed at a4fdabf (raw/df22_resume.txt).
- Shuffled single-process run of the 1530 <=1 s tests (seed 20261203): PASS, 183 s (raw/shuffle.txt).
- FuzzXDeltaEnvelope: default minimization stalls short windows (43 execs/30 s); -fuzzminimizetime 1x gives 247,861;
  P5 seeds lift decoder seed coverage 46.4% -> 70.1% (raw/fuzz_seeds.txt).
- Patches P1-P6 generated, apply-checked on pristine e8e86c5 and verified together in a clean worktree
  (raw/patch_verify.txt, patches/MANIFEST.md).
- FINDINGS.tsv/FINDINGS.md (9 findings + 3 DISPROVEN), REPORT.md (ranking, queue, coverage table, history), README.md.

## Next
- None for this audit. Open for Claude (not this audit): review/apply P1-P6 at the next DF milestone; decide the
  committed allow-skip list (F11-003); mutation matrix before any crash-matrix tiering.
- NOT RUN (exclusions of the LIMITED verdict): full race suite, authority modes, full qualify.sh, tag-gated tests
  beyond vet, env-gated lab lanes, race cost refresh, DF27 churn under -race with P6, more than one shuffle seed.

## Decisions (owner away; recorded here)
- Owner runs the campaign as separate tasks; this run does F11 only, alongside an F12 task that may share compute. F7-F10 are closed and read as evidence only.
- Runs launched from Python inherit LC_CTYPE=C.UTF-8 (PEP 538), which changes the t1run cache identity; cache-reuse checks set LC_CTYPE explicitly (METHOD.md).
- No race full suite, authority-mode suites or full qualify.sh: each would cost tens of minutes beside F12; disclosed as NOT RUN.
- Verdict LIMITED rather than COMPLETE: the normal lane, fast lane and DF21-DF27 history are concluded; race and authority lanes were only sampled.
- Crash-matrix tiering left as an estimate: adopting it without a mutation matrix could drop real coverage.
