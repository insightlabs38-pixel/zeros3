# MA2869 — Default-million-record holdout reproduces the fence gain

The normal writable reload generated two persisted locator runs
covering 1,114,112 actual records in 4,352 V2 packs at the unmodified
1,048,576-record spill threshold. No test fixture inserted locator
rows or forced the store to use a lower resident limit. Compared
read-only fresh-engine reopen with the same sealed source and gate
disabled/enabled, seven reversed pairs on identical bytes.

| Metric | Median paired ratio | Wins |
|---|---:|---:|
| Process CPU | 0.930× | 7/7 |
| Elapsed wall | 0.920× | 7/7 |
| Allocated bytes | 0.931× | 7/7 |
| Allocations | 0.927× | 7/7 |

Both deep verifies passed; all 84 signed ranges and the physical
pack tree matched. The gain survives natural persistence but is
smaller than at four records per pack. This measures full local
reopen on OS-cached files, not cold-media performance.
[Reusable patch](../ma2864/sealed-dense-locator-fence.patch).
