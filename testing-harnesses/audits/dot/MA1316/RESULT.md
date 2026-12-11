# MA1316: reusable JSON output removes repeated streaming allocations

Same streaming typed frames and a synchronous, non-retaining
consumer. Compare Marshal's owned bytes with a reusable Encoder
buffer, trimming exactly its documented final newline. Exact
per-frame bytes first, then all 56 interleaved cells matched
length-prefixed SHA, total bytes and frame count.

| Cohort | IDs / frames | Allocated B, Marshal → reusable | Median encode + consumer wall |
|---|---:|---:|---:|
| Small | 1,024 / 1 | 100,506 → 100,554 | 0.18 → 0.17 ms |
| Wide, production target | 32,768 / 7 | 2,798,598 → 1,373,168 | 4.95 → 4.71 ms |
| Deep, production target | 49,152 / 8 | 3,249,532 → 1,121,874 | 5.38 → 5.23 ms |
| Narrow | 1,024 / 1,024 | 290,742 → 139,586 | 0.71 → 0.66 ms |

Wide/deep reduce allocation 51% and 65% for this isolated stage;
small is parity. This does not reproduce the durable sync/GC
interaction. Only a synchronous Apply consumer may borrow the
reused scratch; legacy collectors still need owned bytes. Follow
with exact durable journals and real production-size heap/time
measurements before selecting an engine alternative.
