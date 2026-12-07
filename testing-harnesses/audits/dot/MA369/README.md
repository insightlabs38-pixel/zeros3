# MA369: Charge native proof order for its own planning

Follow-up to LR199: read all 113,728 distinct raw records through ZeroS3's native packed-record verifier and bounded proof workspace in ten generated packs. Each candidate proves the same full SHA-256 for every record. We compare actual local descriptor opens and hot reads, not a modeled cache. The eight-slot arm emulates active DF49's FIFO with slots around the same one-handle reader; it does not claim to run DF49. The direct order is the bundle's canonical digest order.

| Descriptor slots | Record window | Opens | Read-only wall, ms | Planning + read wall, ms |
|---:|---:|---:|---:|---:|
| 1 | Direct | 61,878 | 215.73 | 215.78 |
| 1 | 128 | 6,661 | 92.52 | 109.44 |
| 1 | 4,096 | 280 | 76.62 | 109.54 |
| 1 | Global | 10 | 55.17 | 97.20 |
| 8 | Direct | 2,568 | 84.33 | 84.33 |
| 8 | 128 | 2,426 | 83.19 | 100.78 |
| 8 | 4,096 | 280 | 95.36 | 140.51 |
| 8 | Global | 10 | 54.76 | 93.58 |

The table is paired-metric six-sample medians from three processes. Planning includes the extra order's allocation/copy/sort but not the common digest order. Some timed lanes contain large host/GC outliers; keep the raw grid. The original read-only run made global order look attractive even with eight slots. Charging its plan removes the apparent speedup here despite a 99.6% lower open count. The one-slot result is real but mostly displaced by the simpler FIFO baseline. No reorder patch selected. This is not end-to-end import, cold media or a remote-read test and excludes fallback, source rereads, and write paths. A future cold-tier test should run against truly cold backends, and a seekable repair mode must revalidate archive payloads on reread rather than trusting offsets.

Run with closed DF48 through MA368's exact reconstructed zeros3.go, and set MA369_PACKS to a pipe-separated list corresponding to evidence/pack-fixtures.txt, in order. Example: go test -v -count=3 -run '^TestMA369NativeRawProofOrder$' zeros3.go ma369_proof_order_test.go. Columns in the paid-plan log are slots, window, arm index, records, opens, read CPU microseconds, read wall microseconds, planning CPU microseconds, planning wall microseconds. baseline_test.go.txt preserves the initial unpaid experiment without creating duplicate tests.
