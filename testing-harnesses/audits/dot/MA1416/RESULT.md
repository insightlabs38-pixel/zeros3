# MA1416: one seal-tail allocation instead of copying the full index

Reserve 64 footer bytes in the index capacity, but hash only the unchanged index slice. The existing append and single positional write are unchanged, including write length, ordered fences, fsync and proof. This is independent of the dense staged-builder slabs in MA1415.

| Shape | Format | Median whole-seal allocation | Whole-seal wall | Faster |
|---|---|---:|---:|---:|
| 50 objects | v1 | 27.34→20.42 KB | 448→380 µs | 3/6 |
| 50 objects | v2 | 27.16→20.38 KB | 315→303 µs | 4/6 |
| 4,200 objects | v1 | 1.87→1.32 MB | 19.68→18.02 ms | 4/6 |
| 4,200 objects | v2 | 1.87→1.32 MB | 13.99→16.05 ms | 3/6 |

All 48 real seals generated exact pack bytes, with full proof, deep reopened verification and exact sampled object bodies. Large-shape paired savings were at least 548 KB in every pair for both formats. Wall timing is mixed, particularly v2. Treat this as deterministic allocation removal, not a latency or disk-space win; qualify the one-change patch separately against the existing segment failure and recovery tests.
