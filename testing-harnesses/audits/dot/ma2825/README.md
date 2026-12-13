# MA2825: bound verifier borrowing to small all-raw packs

In one binary, stock, broad borrowing and a 256 KiB all-raw guard
verified the same file identities and rows across 144 runs and 1,152
full scans. The guard excluded coded and wide controls, and requires
both callback fields to be nil. It never bypasses record or whole-file
verification.

| Guarded full verifier | V1 CPU / allocated bytes | V2 CPU / allocated bytes |
|---|---:|---:|
| 32 raw 4 KiB records | 0.512× / 0.360× | 0.505× / 0.360× |
| 1,024 short raw records | 0.595× / 0.533× | 0.685× / 0.502× |
| Late wide raw control | 1.040× / 1.000× | 0.991× / 1.000× |

All 24 eligible paired comparisons improved on CPU and allocation.
Untaken coded controls also showed timing differences (up to 16% CPU),
so don't infer a general speedup or exact CPU parity from the controls.
The wide V1 guarded arm was still 4% slower by median; it did not save
allocation or enter the borrowed path. Retain the narrow shape;
[MA2827](../ma2827/PLAN.md) qualifies a clean patch and real verifier
callers independently. [Evidence](raw/summary.json).
