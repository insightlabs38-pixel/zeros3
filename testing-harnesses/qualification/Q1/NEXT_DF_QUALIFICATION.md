# Qualifying a DF batch (from Q1 onward)

Durable instructions for every later DF batch. They replace `deep-frontier/DF30/qualify.sh`, which is kept only as
the historical record of DF29-DF31 (it reuses any `.done` file, of any binary, failed or not: raw/df30_receipts_repro.txt).

**Read at startup:** this file, `qualification/Q1/README.md` (limits) and the previous batch's `raw/qual/summary.tsv`.

## Commands (repository root, Go per go.mod, 4 vCPU class)

| What | Command | Cost |
|---|---|---|
| Fast check (every checkpoint) | `scripts/validate.sh fast` | gofmt, vet, source maps, the ~1880 tests recorded at <= 1 s; refuses (exit 2) when > 10% of tests have no recorded cost |
| Root-suite qualification | `Q_OUT=testing-harnesses/deep-frontier/DFnn/raw/qual T1_TIMEOUT=40m scripts/validate.sh root-qualify` | all ~2150 tests, strict gate; ~9.5 min wall fresh (Q1: 559.5 s) |
| Targeted race | `cd testing-harnesses && go run ./harness/t1run -mode race -run '^(TestDFnn\|...)' -test-timeout 30m -evidence ../OUT/t1-race.json -summary ../OUT/race.tsv` | choose the set and timeout first; never go test's default 10 m alarm |
| Authority modes | `scripts/validate.sh authority` (race: `authority-race`) | milestone gate |
| Fuzz (short window) | `go test -run '^$' -fuzz '^FuzzX$' -fuzztime 30s -fuzzminimizetime 1x .` | a failure writes `testdata/fuzz/FuzzX/<id>`: keep it as a regression seed |
| Milestone multi-lane | `scripts/validate.sh qualify OUT SCRATCH` (z4/t1/qualify.sh) | hours; only when the milestone contract asks |

`root-qualify` fails (nonzero) on any FAIL, TIMEOUT, CANCELED, NOT RUN, infrastructure error, a skip that
`z4/t1/skip-policy.tsv` does not allow by exact name and printed reason, a PASS that became SKIP or a test removed
since `z4/t1/baseline-normal.tsv`, or a test that failed earlier for the same binary identity and passes now (flaky).
Acknowledge a legitimate one in a TSV passed as `Q_ACK=FILE` (`KIND<TAB>TEST<TAB>REASON`, kinds `removed`,
`pass-to-skip`, `prior-failure`) and explain it in the report. Never add a regexp or a blanket rule.

## Resume, reuse, fresh
- Interrupted (session end, SIGTERM, kill)? Run the same command again, with the same `T1_TIMEOUT` (it is part of the identity). Results are reused only for the identical
  identity: both binary hashes, mode, timeout, every env variable the sources read, fixture files, referenced tools.
  The evidence names the earlier run (`reused_from_runs`); only missing or failed tests run.
- A new session on a new host rebuilds; if the binary or inputs differ nothing is reused. Do not copy caches between
  hosts. Commit `summary.tsv` and the gzipped evidence JSON, never the cache.
- After a docs/heartbeat-only commit the binary is identical: rerunning reuses everything and costs seconds.
- After any engine or test change, the next `root-qualify` reruns everything for the new binary. Never combine
  results of two binaries into one "full" pass.
- `T1_FRESH=1` ignores reuse; it does not erase failure history (that needs an acknowledgement).
- Known load-sensitive tests (Q1 L-12 bulk proxy, L-20 FB08): if one fails, rerun the same command (only it reruns),
  then acknowledge it as `prior-failure` citing the Q1 evidence; a repeat in the same batch needs investigation, not a second acknowledgement.

## Costs and timeouts
- Refresh costs at each close from the final run: `Q_UPDATE_COSTS=1` on `root-qualify` (written only for a full,
  failure-free selection; race costs only from a race run). Commit `z4/t1/costs-normal.json` and its `.meta.json`.
- Unknown-cost tests are scheduled as 4 s and stay in `-fast`; above 10% unknown `fast` stops: refresh.
- `T1_TIMEOUT` is per test process (default 30 m, 90 m race). Set it from `costs-*.json` (largest normal ~5 min).

## Required evidence in the batch report
`raw/qual/summary.tsv` (per-test status, attempts, run id, skip rule), `t1-normal.json.gz`, the command, the
`test_binary_sha256`, the engine SHA-256, counts per status vs the previous batch (added/removed/PASS->SKIP), the
acknowledgements used, race/authority/fuzz/lab lanes run or NOT RUN. Then copy `summary.tsv` to
`z4/t1/baseline-normal.tsv` in the close commit. A subset (`-run`, `-tests`, `-fast`) is never called full.
