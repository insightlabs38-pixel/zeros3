# LR3: route once before exact lookup across immutable runs

**Verdict: PROMISING for many overlapping locator runs. Do not enable for every store.**
Primary source pin: Q1 tested `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`. Research notes cover eight sources, seven full texts, including three from 2026; Disco access is recorded separately. See [source ledger](SOURCES.md) and [frozen holdout](PLAN.md).

Two original executable panels build hints exclusively from the already-loaded per-run fingerprint tables. **Merged** encodes a projected 12-bit digest tag plus run ID, indexed by a shared prefix. **Blocked** transposes 16 per-run Bloom bits into 32-byte blocks and intersects four cells to get a candidate run mask. Neither author technique is copied verbatim. The candidate mask is not treated as a match. For each retained run the native lookup still checks authoritative row CRC, bounds and exact full digest, and the original preference order decides. Resident levels outside the hint are still searched.

| Frozen 786,432-key native holdout | Stock | Merged | Blocked |
| --- | ---: | ---: | ---: |
| 15 runs, all misses | 863 ns | 87 ns | 106 ns |
| 15 runs, 30% hits | 798 ns | 185 ns | 184 ns |
| 15 runs, all hits | 1,054 ns | 607 ns | 745 ns |
| 15 runs, added metadata | none | 1,587,202 B | 892,320 B |
| 4 runs, 30% hits | 307 ns | 115 ns | 131 ns |
| 4 runs, all hits | 670 ns | 833 ns | 786 ns |
| 4 runs, added metadata | none | 1,710,082 B | 3,359,520 B |

The frozen many-run gate passed for both candidates. Paired mixed latency fell 80% for merged and 76% for blocked, with some severe host-wall-time outliers. The all-hit held-out 4-run lanes were 21% and 17% slower. The merged layout emitted 0.096 candidate runs/miss on the 15-run holdout versus 1.135 for blocked, explaining why cheaper blocked probes did not win wall time there. Blocked padding is much worse with few/unequal runs; its table sizes to the biggest run and has a fixed 16-bit cell for all lanes. No output store bytes were saved: tables are additional resident metadata.

At five dev runs, merged built in 2.88 ms, blocked in 1.07 ms. Using the matching median 30%-hit differences gives a rough CPU amortization point of 23k and 6.4k lookups respectively, before rebuild/distribution costs; these are estimates, not lifetime measurements. Merged is the better many-run default **candidate** with this workload. Do not select it for one run or a hit-heavy 4-run profile without further evidence.

**Correctness and integration boundary.** Every timed scale panel first compared 65,536 lookups per hit mix with the stock engine (including duplicate preference). A separate exactness test compares overlapping copies before and after retirement and with an uncovered resident level. The authentic CDC control used the exact pinned Go source plus the installed Go ELF: 242 unique chunks, 22 native sealed packs, six runs, matching native records and SHA-256 payloads. The tests exercise unchanged native point lookup, not a new production publication protocol. Route ownership must be bound to the exact immutable run prefix. A damaged run's authoritative fallback can discover rows beyond its stored membership, so production must bypass a damaged or replaced group (e.g. one shared atomic invalidation mask) and prove the transition under concurrency before using misses to exclude runs. Oversized run groups and unhinted levels need the native path. No constancy of global run numbering assumed.

No signed GET/PUT, live remote, forced cold I/O, steady-state rebuild under churn or throughput benefit is claimed. The likely next experiment is a snapshot-scoped, pressure-admitted merged view for many similarly sized runs, plus a measured invalidation/rebuild path. A direct row-rank variant would avoid the second native fingerprint search but must preserve record checks and all copies. Keep independent from ancestor MA3 probes.

## Reproduce

Check out the exact source pin in a detached worktree. Copy `MA4/code/ma4_probe_test.go` and `LR3/code/lr3_probe_test.go` into its root; build with Go 1.27.0 and no MA changes: `GOMAXPROCS=4 go test -c -o /tmp/lr3.test`. From that root use `bash <audit>/LR3/code/run.sh /tmp/lr3.test <out>` for the development panel and `LR3_NATIVE_INPUT="zeros3.go:$(command -v go)" bash <audit>/LR3/code/holdout.sh /tmp/lr3.test <out>` for the frozen holdout and readback. Use the actual 1.27.0 Go binary path if not on PATH. `summary.py` summarizes both logs. Go median wall time and paired ratio are independently reported; the ratio is not necessarily the ratio of medians. Only the holdout adds the pre-timing exhaustive query comparison and actual CDC readback.
