# F11 report: where the time goes, what to change, what the history shows

Source `e8e86c5` (research/next, DF27 close), Go 1.27.0, 4 vCPU / 16 GiB container shared with the F12 audit.
"Measured" = run here; "estimated" = arithmetic on measured parts, not run.

## A. Time map (measured: t1run -mode normal -fresh, 4 jobs; raw/t1_summary.txt)
- 2104 tests: 1871 pass, 233 skip, 0 fail (= DF27 receipt). Wall 731 s; summed per-test wall 2974 s; CPU 2278 s.
  On 4 vCPU the CPU floor is ~570 s and the longest test 355 s, so 731 s is near what this host allows.
- Growth since the last full qualify PASS (bf3e82b, 2026-11-19): 1320 -> 2104 tests, summed wall 1074 -> 2974 s, wall 193 -> 731 s.
- Heavy tail: top 3 = 25.5% of summed wall, top 10 = 39%, top 50 = 70%; the 1817 tests at <=1 s sum to 246 s.

| rank | test or setup | wall s | CPU s | what it does |
|---|---|---|---|---|
| 1 | TestB10SpliceCrashMatrix | 355 | 335 | up to 35 SIGKILL cuts (7 hooks x 5 occurrences); per cut: copy lab, helper process, recover, verify, 2 optimizes |
| 2 | TestB8CrashMatrix | 263 | 230 | same pattern on B8: up to 32 cuts (4 hooks x 8 occurrences) |
| 3 | TestRepCodecSeekableRanges | 141 | 198 | codec range reads, multi-core |
| 4-10 | P2 range layouts, Zstd restarts, B10 optimize, P4 real kill, authority loss model, P1B crash matrix, B9 exe | 52-63 each | | |
| - | families | B10 472, Authority 374 (116 tests), B8 346 (9), Rep 305 (228) | | |
| - | sleep-bound | SIGTERM grace tests 32.1 s and 8.5 s at 0.1 CPU-s | | overlap with CPU work under t1run; left alone |
| - | compile | `go test -c` cold 42 s / 105 CPU-s; t1run warm build 15.9 s | | production binary built once per revision (ZEROS3_TEST_BIN) |
| - | hidden lanes | 72 Test + 1 Fuzz behind 13 build tags | | type-checked only (raw/tag_lanes_vet.txt) |

## C/D. Changes ranked by value (patches in patches/, MANIFEST.md)
| # | change | saving | kind | assurance effect |
|---|---|---|---|---|
| 1 | P1 refreshed costs + P2 unknown-cost guard | fast lane 558.6 s -> 60.3 s, both 0 fail | measured | lane definition unchanged (tests <=1 s) |
| 2 | short fuzz windows with `-fuzzminimizetime 1x`; P5 seeds | FuzzXDeltaEnvelope 43 -> 247,861 execs per 30 s | measured | more; P5 adds the DF25 residual decoder path |
| 3 | green mandatory gates: P3 gofmt, P6 race-aware FB08 | validate.sh and qualify.sh can run end to end | measured (gates pass) | race lane runs FB08 again; nothing removed outside -race |
| 4 | qualify DF batches with t1run + committed allow list | 731 s at 4 jobs vs DF27 partitions 1,801 partition-s on 2 workers (>= 900 s wall); re-gate from cache 2.3 s | measured / estimated | per-test evidence, skip gate, resume reruns only unfinished tests |
| 5 | shard B10/B8 crash matrices by hook point across processes | longest unit 355 s -> ~50-70 s per shard (B10 7 hooks, B8 4), so the critical path becomes TestRepCodecSeekableRanges (141 s); helps only on >= 8 cores, ~0 on 4 vCPU (CPU-bound) | estimated | none: every cut still runs |
| 6 | occurrence tiering of crash matrices (normal: first and last occurrence; extended: all) | B10+B8 618 s -> ~210 s (2 of 5 and 2 of 8 occurrences, equal cost per cut assumed) | estimated | reduces normal-lane coverage: adopt only with a mutation matrix showing no killed mutant escapes; NOT done here |
| 7 | P4 b8bench compile fix | lane usable again | measured (vet) | restores a lane |

Dependency-safe qualification queue (each step needs only the ones above it; no in-process parallelism: tests make
795 assignments to package-level variables and none uses t.Parallel, so the safe axis is one process per test or partition):
1. `gofmt -l`, `go vet .` and `go vet -tags <lane>` per tag lane; standalone `CGO_ENABLED=0 go build zeros3.go`; toc_check.
2. `t1run -mode normal -fresh -allow-skip <committed list> -evidence ...` (longest first, per-test processes, resumable).
3. Diff per-test status against the previous batch's evidence; any test that vanished or turned PASS -> SKIP is a stop.
4. Race: `t1run -mode race -run <changed families>` each batch; full race lane at milestones (needs P6).
5. Env-gated lab lanes with their fixtures (explicit list), then `-update-costs` from step 2's full fresh run and commit costs.

## Coverage preservation (what each patch changes)
| patch | before | after | evidence |
|---|---|---|---|
| P1 | fast lane = 1995 tests (787 unknown cost) | 1817 tests measured <=1 s; normal/full lanes unchanged | raw/fast_lane.txt |
| P2 | -fast silently includes unknown-cost tests | same selection, plus a note; -fast refuses >10% unknown (`-max-unknown -1` disables) | t1run tests incl. TestFastRefusesMostlyUnknownCosts |
| P3 | gofmt red | gofmt clean; AST unchanged | gofmt -l empty |
| P4 | b8bench lane fails to compile | compiles; `cmp.Or` = old `cmpOr` for strings | go vet -tags b8bench |
| P5 | 1 seed (60 KB) | 3 seeds; fuzz body and assertions unchanged | raw/fuzz_seeds.txt |
| P6 | FB08 fails under -race; DF27 drain capped at 10x limit in all builds | FB08: under -race only the text-slow improvement bound is skipped, entropy/text-fast and transfer checks still run; normal builds identical. DF27: stall detector kept, total cap = limit outside -race (as before 224a317), 10x under -race | patches/MANIFEST.md |

## Historical assertion verdicts (B)
| batch | change | verdict |
|---|---|---|
| DF21 A0b (de95662) | RepWire kinds 17/18, future kind 19 | legitimate spec change; test now also pins 17/18 |
| DF21 | DF10/DF11 SKIP when fixtures unprovisioned | explicit, SHA-pinned; pass when provisioned (DF21 a0b receipt) |
| DF21 | RX14 watermark fixture writes the coherent pair | follows FB-J2; lone-slot case covered by TestFBJ2IncompleteWatermarkEvidence |
| DF21 | B9 links its fixture with the pinned toolchain | fixture change only |
| DF22 | no test edits; resumed root run | complete by count (2041); "gofmt: clean" is false (F11-002) |
| DF23 | B5 test follows a dictionary API type; FB08 race failure | type change only; FB08 race failure is real and pre-existing (fails at d0f476c) (F11-009) |
| DF24 | allocStore/b7Files exclude the plan cache | load-bearing: counting it fails TestB6JointSelection; cache bounded by eviction test (F11-005) |
| DF25 | TestDF16DefaultEnvelopeUnchanged scoped to the opt-out | still guards: mutant M1 killed; "gofmt clean" false |
| DF26 | ENOSPC on journal write becomes transient | spec change; EIO and failed rollback still poison (M2, M3 killed) |
| DF27 | 224a317 drain on stall, 10x cap | stall detection good; cap widened for normal builds (F11-008) |
| DF20 -> e8e86c5 | per-test status drift | DF21 turned 3 fixture-less failures into skips and fixed 3; after DF21 nothing changed status or vanished |

## Not covered (explicit)
NOT RUN: full race suite, authority / authority-race modes, full qualify.sh (its gates are red as committed), the 72
tag-gated tests (vet only), env-gated lab lanes (no corpora here), race cost refresh, crash-matrix tiering mutation
matrix, more than one shuffle seed, other fuzzers' minimization behaviour. Timings are from one shared 4 vCPU host.
