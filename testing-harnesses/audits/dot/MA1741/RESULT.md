# MA1741: don't promote a blocked span to an impossible whole-chunk admission

Pinned DF77/78 engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`. A repeated span currently reads the entire chunk to let the decoded cache admit it. A shard cannot insert a chunk costing more than its individual cap. In the trial the existing cached-data lookup still wins, and only a chunk provably unable to fit skips repeat-triggered promotion. No local raw proof or format change.

The signed source is a deterministic 8 MiB B5-text object in a verified native blocked pack; 12 range offsets target blocked records too large for a 1 MiB cache shard and small enough for the 8 MiB control. Seven alternating pairs, two budgets, four bursts: 1,344 exact signed responses. Last-burst medians across 12 × 4 KiB reads:

| Budget | File bytes (stock → guard) | File calls | Handler ms |
|---|---:|---:|---:|
| 1 MiB | 388,970 → 148,965 | 12 → 24 | 3.02 → 1.04 |
| 8 MiB | 0 → 0 | 0 → 0 | 0.066 → 0.066 |

The cold 1 MiB arm is byte/call-identical, and the 8 MiB arms both hit zero pack-file data by burst 2. File-boundary counters are not physical disk traffic. The call-count trade-off needs separate remote control. Apply the test-only engine diff and copy the test to the pinned full root Go package: `go test -short -run '^TestMA1741UncacheableBlockedRanges$' -count=1 -v`. The trial hook is deliberately used serially.
