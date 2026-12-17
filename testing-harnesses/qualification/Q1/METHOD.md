# Q1 method

Host: one cloud container, 4 vCPU, 15 GiB, cgroup v1. Root module builds with go1.27.0 (GOTOOLCHAIN auto),
`testing-harnesses` with go1.25.0. No test touched a user store or a remote bucket: every store is a `t.TempDir`, and
t1run withholds ambient `AWS_*` from test processes. No cloud, media or power-loss claim is made.

## Order of work
1. Baseline: the pre-Q1 runner, fresh, all 2142 root tests at 4 jobs (612.9 s wall; one flaky failure, L-12).
2. Reproduce before fixing: DF30 receipts (L-01) and the validate.sh stamp cache (L-02) with scripts in `repro/`, run
   against the old code in a scratch copy, then against the new code.
3. Harden t1run test-first: every behavior in `harness/t1run/q1_test.go` drives a throwaway module (the fixture in
   `negative_test.go`) through the real binary: stale/forged/corrupt records, kills, interrupts, two runners, flakes,
   skips, removed tests, examples, costs, credentials.
4. Reconcile F11 P1-P6 one by one (LEDGER), each with before/after evidence in `raw/`.
5. Measure: matched runner A/B on a fixed 340-test selection (fresh caches, same binary, same costs, sequential legs,
   1 s process-tree sampler); fast lane cold and warm; B10 CPU profile; fuzz seed comparison (each leg in its own empty
   working directory and fuzz cache, so no corpus or crasher leaks between legs or into the repository).
6. Freeze the source, then one fresh exhaustive strict normal run through `scripts/validate.sh root-qualify` with a cost
   refresh, targeted race, static gates and standalone build at the same revision.

## Rules applied
- A result counts only for the identity it was produced under (both binary hashes, mode, timeout, Go version, env the
  sources read, tools, fixtures). Subsets are never called full; numbers from different binaries are not combined.
- Engine change only for a confirmed defect with a failing-first regression test (L-03), line-neutral so the
  source maps stay valid.
- Mutants were built in scratch worktrees only and never committed.
- Time-boxed investigations that did not find a root cause are reported as HANDOFF, not as fixed.
