# F11 method

Audited source: `e8e86c5` (research/next, DF27 close). Engine `zeros3.go` there is byte-identical to the DF27
qualified engine `fcc250c`; the test files include the in-batch test-only fix `224a317`. Historical checks build
older commits in detached worktrees pinned to the SHA named in each evidence file. Go 1.27.0 (pinned toolchain),
4 vCPU container, no remote/real stores, no paid infrastructure; every store is a fresh `t.TempDir`.

## Part A: coverage and timing map
1. Inventory: `go test -c` once (`raw/build_times.jsonl`), `-test.list .` (`raw/test_list_e8e86c5.txt`), AST
   declaration scan of every `*_test.go` for build tags (`raw/tag_lanes_vet.txt`, one `go vet -tags` per lane
   because the union of all tags does not compile).
2. Per-test cost: one full root run through the repository's own runner `testing-harnesses/harness/t1run`
   (`-mode normal -fresh -update-costs`, 4 jobs, isolated process per test, per-test wall/CPU/RSS/disk).
   Evidence JSON is compressed in `raw/`; `code/analyze_t1.py` turns it into `raw/t1_summary.txt` and
   `raw/t1_per_test.tsv` (heavy tail, sleep-dominated tests, families, skips vs qualify's allow-skip list,
   fast-lane selection under the committed and the refreshed cost files). No other heavy job ran during it.
3. Global seams: `code/seams` lists every package-level variable a test assigns, whether a `defer`/`t.Cleanup`
   restores it, `os.Setenv/Chdir`, `t.Setenv`, `t.Parallel` (`raw/seams.tsv`).

## Part B: historical integrity
1. `code/funcdiff` diffs every root test function (AST, by name) across each DF boundary DF21..DF27
   (`raw/testdiff/DF2x.tsv`: added/removed/modified/moved, Fatal/Error and Skip call counts). Every modified
   test was read by hand against the batch's stated reason (`-dump NAME`).
2. Focused re-executions at the commit that introduced a change (detached worktree pinned to that SHA) where a
   claim needed a run, e.g. race timing of TestFB08NativeWireSelection, cache-exclusion byte counts (an overlay that only prints what
   allocStore/b7Files skip, `code/overlays/`), the DF22 resumed-run totals against `-list` at a4fdabf, one shuffled
   single-process run of the <=1 s tests, and FuzzXDeltaEnvelope with and without the proposed seeds (30 s each,
   4 workers, fresh fuzz cache; seed-only coverage with `-coverprofile`). These ran one at a time (`code/run_checks2.sh`).
3. Mutation checks: a one-line deliberate engine regression in a scratch worktree, then the specific test that
   claims to guard it must fail (`raw/mutation/*.txt`). Mutants are never committed to the engine.

## Part C: efficiency
Candidate changes are unified diffs under `patches/` against `e8e86c5`, each `git apply --check`ed on a pristine
worktree and exercised in a clean worktree; see `patches/MANIFEST.md`. Savings are labelled measured or
estimated. Nothing here was applied to research/next.

## Runner cache identity and the environment
t1run reuses a cached result only when its identity matches: runner version, test-binary hash, mode, Go version,
fixtures, GOOS/GOARCH/NumCPU, timeout and every `ZEROS3_*`, `GO*`, `TZ`, `LANG`, `LC_*` variable. Python 3 sets
`LC_CTYPE=C.UTF-8` for child processes (PEP 538), so a run started through `code/rtime.py` and one started from the
shell have different identities and do not share results. Cache-reuse checks here set `LC_CTYPE` explicitly. This is
the runner working as designed, not a defect.

## Co-location
The F12 audit ran in another session on the same 4 vCPU host. The full t1run run, the fast-lane runs and the fuzz
runs were started when no other heavy job of this audit was running; F12 activity was not controlled, so wall times
are upper bounds and comparisons are within this host and session only.

## Statuses and severities
CONFIRMED (reproduced here), PROBABLE (strong static evidence, not executed), UNCONFIRMED, DISPROVEN,
ALREADY_FIXED. Severity reflects assurance or development-time impact on this project, not exploitability.
