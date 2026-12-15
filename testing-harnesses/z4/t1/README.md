# Z4-T1 test execution

`harness/t1run` (module `testing-harnesses`) builds the root test binary and the production binary once per
source revision and runs the tests as isolated processes under CPU, memory and scratch-space budgets, longest first.

| Command | |
|---|---|
| `scripts/validate.sh fast` | gofmt, vet, source/test maps, tests recorded as costing at most 1 s |
| `scripts/validate.sh test` / `race` / `authority` / `authority-race` | the full root suite in that mode |
| `t1run -mode normal -run REGEXP` | any subset (affected subsystem) |
| `t1run -need-disk PATH=MIB` | exit 3 unless the filesystem has that much free space (used before the multi-GiB qualification steps) |
| `scripts/validate.sh root-qualify` | strict, resumable qualification of the whole root suite (`Q_OUT`, `Q_BASELINE`, `Q_ACK`, `Q_UPDATE_COSTS`) |
| `qualify.sh OUT [SCRATCH]` | final qualification of the tree: `summary.tsv` (every attempt), `qualification.json` (the verdict) |

## What a pass means

A test passes only when its process also ended cleanly: exit 0, the final `PASS` line, a result line for every selected
test and none for others, no failed subtest under a passing parent. A nonzero exit, a signal, a timeout or a crash after
every test reported PASS (TestMain teardown, a hang) fails the whole process; a crash in a batch fails the test that was
running and reruns the rest one process each. Statuses are distinct: pass, fail, skip, timeout, canceled, notrun
(never started), infra (the runner, not the test). Only a complete pass is reused. With `-strict` a skip passes only if
`skip-policy.tsv` names that exact test, the mode and the reason it printed; `-baseline` (a previous `-summary` TSV or
evidence) makes a removed test or a pass that became a skip fail unless `-ack` names it; a test that failed earlier for
the same identity and passes now fails as flaky unless acknowledged. An empty selection is an error, an interrupted run
exits 130, kills its process groups and records the unfinished tests as canceled.
`harness/t1run/negative_test.go` and `q1_test.go` drive every one of these cases against a throwaway module.

## Cache

Results are cached per test under `sha256(runner version, test binary, production binary, mode, flags, timeout, Go
version, environment that matters (ZEROS3_*, GO*, locale and every variable the sources read, by name and value hash),
tools the sources exec, fixture files and the files those variables point at, CPUs)`. Entries are published by rename after
an fsync and read back only as a complete pass of exactly this identity, written by a recorded run. Every run has a
generation (`runs/<id>`: liveness lock, attempt journal); a second runner of the same identity waits and reuses, and
processes left by a killed runner are swept by their run marker. Test binaries are reused only if their sha256 sidecar
matches. Ambient AWS_* credentials are withheld from tests. `-fresh` ignores the cache; `-update-costs` rewrites
`costs-*.json` atomically (refused for subsets and for the other mode's file); `-add-costs` adds a complete plain
normal (or race) run's measurements for the tests the file lacks and changes no entry, listing each addition in the
`.meta.json` sidecar (e.g. `-tests <names without a cost> -add-costs`); `-fast` refuses when more than `-max-unknown` of
the selection has no recorded cost.

## Qualification

`qualify.sh` runs the steps of `steps.sh`. The verdict is computed from the last attempt of every mandatory step on the
current source fingerprint (`qual_summary.py fingerprint`: every tracked or unignored file except `results/` directories, so
committing the evidence does not change what it certifies); a failed, interrupted, skipped or missing mandatory step, or
rows recorded for other sources, make the script exit nonzero. Earlier failed attempts and invalidated rows stay in
`qualification.json`. `QUALIFY_ONLY=REGEXP` reruns selected steps and appends; `QUALIFY_FRESH=` lets the t1 steps resume from cached passes. `qualify_test.sh` is the negative controls.

Timings measured on 4 vCPU / 15 GiB: `results/speedup.json`; Q1 runner and lane measurements:
`../../qualification/Q1/`. The historical DF30 `qualification/DF30/qualify.sh` partition receipts are superseded (Q1 L-01).
