# F20 holdout (frozen before the first holdout fetch)

Frozen after the dev results (batches A to C) and before any holdout input was fetched. Nothing here may be
changed after the fetch; a failed hypothesis stays failed and is reported as such.

## Inputs

`code/fetch_f20.py holdout`: npm packages no earlier audit (F7 to F19) fetched, sha512-checked against the
registry; a version the registry does not serve is skipped and logged, never substituted.

| Family | Package, member | Versions |
| --- | --- | --- |
| sass-js | sass, `sass.dart.js` | 1.83.0, 1.83.1, 1.83.4, 1.84.0, 1.85.0, 1.85.1 |
| ech-js | echarts, `dist/echarts.js` | 5.4.3, 5.5.0, 5.5.1, 5.6.0 |
| oxide-node | @tailwindcss/oxide-linux-x64-gnu, native module | 4.0.0, 4.0.1, 4.0.3, 4.0.6, 4.0.9, 4.0.14 |
| emoji-json | emoji-datasource, `emoji.json` | 15.0.0, 15.0.1, 15.1.0, 15.1.1, 15.1.2 |
| npmC | highlight.js 11.11.1, mathjs 14.0.1, socket.io 4.8.1, terser 5.37.0, cheerio 1.0.0, postcss 8.4.49, protobufjs 7.4.0 | one object per file |
| tgz | whole tarballs | sass 1.85.0, echarts 5.6.0, postcss 8.4.49, mathjs 14.0.1 |
| controls | seeded random and small objects (seed 2001) | |

Trace: `code/make_trace_f20.py manifest-holdout.tsv holdout` (seed 2002, same 24-epoch phase layout as dev; the
alias family is the smallest V family by bytes, chosen by the generator). Before this freeze only registry
publish-time metadata of some of these packages was read (`code/lines_probe.py`, F21 gate); no holdout content.
No-prune control trace: the same trace without its prune ops.

## Baseline, builds and lanes

Engine a87a40f with research patch 3 (`bin3`, `raw/builds-v3.tsv`); every lane is a fresh store replaying the same
trace; `code/batch_h.sh` runs them one at a time on the same host as dev (4 vCPU, nothing else CPU-heavy).
Schedules as dev: CUR = e0 0-5, e0p 6-8, e1 9-11, e2 12-14, e3 15-17, e2 18-23; M1 = CUR with e3m at 15-17;
REP = the reproducible-flag builds r0, r0p, r1, r2, r3, r2 on the same epochs.

| Lane | Schedule | Env |
| --- | --- | --- |
| off-cur | CUR | cache off (reference plans and regeneration control) |
| static3 | e0 all epochs | |
| cur, cur-ret | CUR | executable identity; `-ret`: complete passes keep unused entries |
| sem3, sem3-ret | CUR | `ZEROS3_F20_IDENT=sem` |
| sem3-m1 | M1 | `ZEROS3_F20_IDENT=sem` |
| cur-repro | REP | executable identity, reproducible build flags |
| static-noprune | e0, no-prune trace | (F21 gate input) |

## Metrics and hypotheses

Saving at epoch e = optimize CPU of off-cur minus static3 at e. Excess of lane X at e = X minus static3 at e.
Identity-change epochs: 6 (other build path), 9 (doc-only commit), 12 (CLI-string commit), 15 (real producer
change), 18 (rollback to e2).

| Id | Hypothesis | Pass if |
| --- | --- | --- |
| H1 | Executable identity throws away the cache at every upgrade, needed or not | cur's excess at each of 6, 9, 12, 18 is >= 50% of the saving at that epoch |
| H2 | Semantic identity keeps reuse across unrelated upgrades | sem3's excess at each of 6, 9, 12 is <= 25% of the saving at that epoch, and sem3's optimize CPU total is <= 0.85x cur's |
| H3 | Semantic identity does not reuse across a real producer change | sem3's excess at 15 is >= 50% of the saving at 15 |
| H4 | The upgrade canary has no false alarms on correct builds | sem3 and sem3-ret: canary failures = 0 |
| H5 | The canary catches the unbumped producer change (mutant m1) on upgrade and on rollback | sem3-m1: >= 1 canary failure at 15 and >= 1 at 18, each followed by a purge |
| H6 | Retention makes the rollback warm | cur-ret and sem3-ret excess at 18 <= 25% of the saving at 18; cur and sem3 excess at 18 >= 50% |
| H7 | Reproducible flags keep reuse across path and doc-only rebuilds, not across the CLI change | cur-repro excess at 6 and 9 <= 25% of the saving; at 12 >= 50% |
| H8 | Exactness | every lane: every current and retained version read back byte-exact, `verify -deep` clean; plans identical to off-cur at every epoch for static3, cur, cur-ret, sem3, sem3-ret, cur-repro |
| H9 | (F21 gate) Keeping pruned versions buys later arrivals nothing on in-order histories | static-noprune final store allocation >= static3's final allocation minus 1%; its epoch-19 optimize CPU >= static3's |

An epoch whose saving is under 2 CPU-s cannot discriminate; such an epoch is reported as NOT_DISCRIMINATING for
H1, H2, H6 and H7 rather than passed or failed. Noise: dev's repeated no-upgrade lanes (static vs static3)
differed by 2.8% in total optimize CPU and by up to 2.6 CPU-s in one epoch; one sample per lane.

## Correctness conditions

Read-back of every version the trace implies (`zeros3_f19_read_test.go`), `verify -deep -json` rc 0, plan digest per
epoch against off-cur. A lane with any mismatch fails H8 regardless of its CPU.
