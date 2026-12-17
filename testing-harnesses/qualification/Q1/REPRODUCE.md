# Reproduce Q1

From the repository root of `research/next` at the tested revision (see README). Scratch output goes to a temporary
directory; nothing touches a real store or bucket.

| What | Command | Expect |
|---|---|---|
| t1run behavior (stale records, kills, interrupts, flakes, policy, costs) | `cd testing-harnesses && go test -count=1 ./harness/t1run` | ok (~30-40 s) |
| same, race | `cd testing-harnesses && go test -race -count=1 ./harness/t1run` | ok |
| DF30 receipt flaw vs t1run | `bash testing-harnesses/qualification/Q1/repro/df30_receipts.sh` | A/B/C reproduced on DF30 script, A'/B'/C' refused |
| validate.sh stamp cache | `bash testing-harnesses/qualification/Q1/repro/stage_cache.sh` | new: cached=1/0/0 |
| engine regression (L-03) | `go test -count=1 -run '^(TestXDHeaderRejectsWrappedSizes\|FuzzXDeltaEnvelope)$' .` | ok |
| fast lane | `scripts/validate.sh fast` (`T1_FRESH=1` for cold) | ~90 s cold, seconds warm |
| full strict qualification | `Q_OUT=/tmp/q1qual T1_TIMEOUT=40m scripts/validate.sh root-qualify` | exit 0, `summary.tsv`, ~10 min fresh |
| resume after an interrupt | rerun the same command | only unfinished or failed tests run; `reused_from_runs` in evidence |
| P6 race checks | `go test -race -count=1 -timeout 25m -run '^(TestFB08NativeWireSelection\|TestDF27OnlineOptimizeChurn\|TestDF27ShutdownDuringSlice)$' .` | ok |
| tag lanes | for each tag set in `raw/vet_tags_after.txt`: `go vet -tags <set> .` | all but `df15framing` (L-16) |
| fuzz seed comparison | `raw/fuzz_seed_compare.txt` lists the binaries and the per-leg command (own empty cwd, own `-test.fuzzcachedir`) | |
| flake stress (L-12) | loop in `raw/bulk_proxy_flake.txt` | a few % failures under 6-way load |

Wall times are for 4 vCPU; scale accordingly. Do not run fuzzing from the repository root unless a new crasher should
be written to `testdata/fuzz`.
