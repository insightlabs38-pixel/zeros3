# MA972: synchronous verified staging is promising only for short SQLite ranges

Both arms already allocate a request-sized buffer. The candidate avoids the producer goroutine and channel only when the short SQLite range can finish into an owned slice; it never publishes that slice after an error or an unexpected length. All 1,280 timed direct native ranges and four whole proofs were exact. The bounded writer also passed success, error, short, and excess-data control cases. No signed server timing in this test.

| Fixture | Lane | Paired CPU | Paired wall | Allocated bytes | Allocations |
|---|---|---:|---:|---:|---:|
| dense-512 | node-crossing | 0.802 | 0.757 | 0.995 | 0.942 |
| dense-512 | one-page | 0.737 | 0.686 | 0.995 | 0.914 |
| dense-512 | spread-4k | 0.782 | 0.810 | 0.989 | 0.970 |
| dense-512 | wide-64k | 0.980 | 0.983 | 0.985 | 0.997 |
| overflow-4096 | node-crossing | 0.624 | 0.660 | 0.990 | 0.942 |
| overflow-4096 | one-page | 0.883 | 0.813 | 0.983 | 0.914 |
| overflow-4096 | spread-4k | 0.616 | 0.657 | 0.974 | 0.932 |
| overflow-4096 | wide-64k | 1.284 | 1.258 | 0.974 | 0.981 |

The short direct timings often improved, but 64 KiB wide reads on the overflow fixture went 1.26× on wall and 1.28× on process CPU. The extra memory savings over a bounded async stage are small. Do not select this without independent signed behavior at a stricter 16 KiB threshold; MA975 measures that head-to-head. The larger allocation win in MA971 is independent.
