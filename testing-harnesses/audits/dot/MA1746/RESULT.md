# MA1746: reuse sorted authority inventory, with or without a membership map

Native DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Arm 0 is current inventory map then sort again at finish. Arm 1 keeps the original sorted inventory as well as the map. Arm 2 keeps only sorted keys and does exact full-digest binary search. Both trial arms compact duplicate keys like the stock map. All reports, exact keyed digests and lengths, and 42 signed 4 KiB responses matched.

| Fixture | Allocation bytes (stock / retained order / exact binary) | Median scan ms |
|---|---:|---:|
| B5: one pin, two deltas | 53,016 / 52,720 / 52,432 | 0.075 / 0.072 / 0.073 |
| B5 + 192 pins | 1,614,992 / 1,598,568 / 1,579,760 | 3.06 / 3.22 / 3.08 |

Seven interleaved triples per fixture. At this scale neither route justifies changing the default: 1–2% allocated-byte improvement at best, no robust CPU win. The independent grouped-inventory map-elimination trial MA1747 addresses an earlier operation and showed larger measurable allocation savings. Large ordered membership is tracked by LR582/583, whose CPU/space curves should not be transplanted directly into a native GC result.

Apply the test-only diff against pinned DF79, add the adjacent root suite test, and use the source-text fixture in `../tmp/rev0-file0` (pinned SHA-256 in raw/input.log). Run `go test -short -v -count=1 -run '^TestMA1746AuthorityInventory$'` serially.
