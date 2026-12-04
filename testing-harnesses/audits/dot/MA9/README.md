# MA9: lower replay overhead and preserve GC settings during store open

**EFFECTIVE.** Read 15992–17961 on Q1-tested source `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`. Six disjoint native candidates following the staged comparison; no defaults or disk formats changed. [Coverage notes](REVIEW.md), [method](METHOD.md) and [exact patches](patches/).

| Lane | Matched result | Decision |
|---|---|---|
| Short replay buffer | Empty scan 1,048,746→0 B/op; tiny scan 1,048,842→424 B/op. Warm **actual shared open** 1,109,584→60,436 B/op and −76.1% paired median wall (all five −78.9%…−73.5%). Long scan allocation nearly unchanged. | PATCH_READY, requalify on the live engine. |
| Borrow already-buffered data in non-retaining replay | 8,192 small frames: six→four allocations but noisy timing, and real shared-open median +8.9%. | NO_BENEFIT for adoption; complexity not earned. |
| Use stdlib byte comparator for page keys | Long common prefix −44.1% paired median but +7,359 B/op and one→12 allocations; ordinary prefix median +11.8%. | REGRESSION, retain the control. |
| Inline short-key validation scratch | 48→0 B/op and two→zero allocations for short keys, but no repeatable timing gain; medium prefix 224→384 B/op. | NO_BENEFIT across the measured panel. |
| Allocation-free fixed-width page comparison | Follow-up: −25.5% / −56.8% / −70.5% point lookup time on short / medium / long prefixes; all five pairs improved for each, allocations unchanged. | PATCH_READY for a live signed-path profile. |
| Scope GC tuning across overlapping opens | With caller GOGC 123, baseline returns **400 / 123 / 400** at both active / second active / both done; patch returns **400 / 400 / 123**. | PATCH_READY, correctness of process setting. Do not infer throughput or store damage. |

The reader keeps frame bounds, type/version, CRC, sequence, apply-error precedence, watermark and recovery semantics. Only short default-journal reads change buffer size; grouped journals are untouched. The GC patch applies the existing elevation only on the first open and restores it when the last leaves. It coordinates these opens, not unrelated external SetGCPercent calls.

**Qualification:** five alternating paired repeats in Go 1.27.0, GOMAXPROCS=4, single EPYC 9V74. Results apply to this native scan/page and one tiny warm filesystem store, not signed reads or recovery I/O. Exact full and suffix replay (retained/borrowed rows, buffer edges, large frames), native page checks, affected engine suites and exact patch reapplication. The ordinary-checkpoint test initially failed on the stdlib comparator with an overlay-count mismatch; retained the failure. Subsequently it passed 12/12 alone and 10/10 in the original selection on both control and comparator. Initial cause unconfirmed; this is not clean full-suite qualification. Ten existing ListObjectsV2 tests passed on both control and word comparator. GOGC candidate passed five focused race-enabled trials. No power-loss claim.

**Reproduce:** `bash code/run.sh REPO /path/to/go SCRATCH`. In the isolated opengc checkout: `GOMAXPROCS=4 CGO_ENABLED=1 go test -race -count=5 -run '^TestMA9OverlappingOpensRestoreGOGC$' -v zeros3.go ma9_opengc_test.go`. [Raw paired results](raw/summary.tsv) and [raw qualification](raw/).
