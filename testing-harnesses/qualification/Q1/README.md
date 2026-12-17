# Q1: qualification infrastructure, reliable resumption, test cost

**Verdict: Q1_EFFECTIVE.** Tested revision `133703d` on `research/next` (later commits change evidence, docs, costs
and the baseline only). Engine `zeros3.go` sha256 `fba99663...`, test binary `e7066cea...`, go1.27.0, 4 vCPU / 15 GiB.

## Outcome
- **Runner (t1run-v3).** A result is reused only for its full identity: both binary hashes, mode, timeout, Go version,
  every variable the sources read, the tools they run and the fixtures. Each run has a generation (lock and journal),
  and orphaned processes are swept. Statuses are distinct (pass/fail/skip/timeout/canceled/notrun/infra). The strict
  gate checks an exact skip policy (243 rules), a baseline with acknowledgements, and flaky sequences. 14 new tests
  (`harness/t1run/q1_test.go`) cover this, including under `-race`.
- **DF29-31 receipt flaw reproduced and refused (L-01).** DF30's `qualify.sh` let an orphan from a killed run report
  "0 pass" for a binary it never ran. Also fixed: the validate.sh stage stamp cache ignored env and fixture changes (L-02).
- **Engine defect found and fixed (L-03).** `xdParseHeader` let uint64 sizes >= 2^63 through; the new fuzz seeds
  found it. The fix is line-neutral and the format is unchanged; there is a failing-first regression test and a seed.
- **F11 P1-P6 reconciled.** P1, P4, P5 fixed; P3 already fixed; P2, P6 adapted (`LEDGER.md`).

## Coverage and cost (`raw/`)
| | before | Q1 |
|---|---|---|
| Full root suite, fresh, 4 jobs | 612.9 s, 2142 tests | 559.5 s, 2143 tests (CPU floor ~513 s) |
| Resume after interrupt / docs-only commit | DF30: unsafe reuse | only unfinished or failed tests; 5.9 s |
| `validate.sh fast` (t1run part, fresh) | 558.6 s with stale costs (F11, e8e86c5) | 65.8 s; whole lane 86 s cold, 3 s warm |
| Matched 340-test A/B, 4 jobs | 77.4 s | 68.0 s, identical outcomes |

Final strict run: 1900 pass, 243 policy skips, 0 unexpected, baseline compared 2143 (1 added). FB08 failed once
under load. It was investigated (L-20) and acknowledged as a prior failure in the resumed run (`raw/qual/`). Targeted
race passed: 9 engine tests and the t1run package. Fuzz seeds raised coverage-guided discovery 2-2.6x. Static gates,
the stdlib-only standalone build and the reproducible build pass. Sharding or tiering B10/B8 saves ~0 on 4 vCPU (L-17).

## Risks and limits
- Pre-existing flaky tests: FB08 wall-clock probe (L-20) and the bulk replicate reverse-proxy test (L-12), both handed off.
- The skip policy has been validated in normal mode only; a race or authority run may surface mode-specific skips,
  which fail closed. Race costs were not refreshed. `df15framing` does not compile (L-16).
- A residual-copy bound is defended only by fuzzing; a mutant survives 45 s windows (IDEAS).
- `scripts/check_identity.sh` fails on 10 commits from 2026-11-22, before Q1. Every Q1 commit carries the required
  identity.
- No real cloud, media or power-loss claim. Every test store is a temporary directory, and ambient AWS_* is withheld.

## Canonical command
`Q_OUT=<dir> T1_TIMEOUT=40m scripts/validate.sh root-qualify` (resume: run it again with the same T1_TIMEOUT).
Next batches: `NEXT_DF_QUALIFICATION.md`. Details: `LEDGER.md`, `METHOD.md`, `REPRODUCE.md`, `IDEAS.md`.
