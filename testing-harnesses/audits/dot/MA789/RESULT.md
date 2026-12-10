# MA789: Stock sealed history is already a stronger size baseline

Exact DF63: cloned test stores, invoked the existing whole-frame DEFLATE seal, verified real stock segments/descriptor and exact checkpoint-free namespace replay. Existing stock segments are measured; same-boundary LZ4 only uses a hypothetical current-format byte ledger. No LZ4 seal file was published.

| Flat fixture | Raw logical | Stock sealed logical | Stock allocated disk | Same-boundary LZ4 estimate | Stock replay CPU / raw |
|---|---:|---:|---:|---:|---:|
| Compact insert | 466,253 B | 248,813 B | 258,048 B | 270,278 B | 1.339 |
| Compact overwrite | 934,468 B | 581,884 B | 589,824 B | 633,605 B | 1.519 |
| Legacy JSON overwrite | 2,466,900 B | 724,241 B | 733,184 B | 1,210,557 B | 1.991 |

The compact LZ4 estimate is ~8.6–8.9% bigger than stock sealed history, even with the same frame boundaries; JSON premium is ~67%. The stock seal covers the exact logs here and physical totals include the sparse residual journal, descriptor and segments, not the rest of the store. Warm paired replay timings, nine rounds; larger JSON CPU samples were noisier. [MA792](../MA792/PLAN.md) tests the real full sealed replay with an isolated read-only shadow decoder. No stock policy or format change.