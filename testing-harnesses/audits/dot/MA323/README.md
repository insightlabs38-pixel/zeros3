# MA323: Don't allocate or walk a transfer queue for a fully reused sync

**Selected.** Return after worker validation, but before scanning the
descriptor list, when negotiation finds no missing digests. A nonempty
v1 queue reserves no more than the smaller unique or missing set.
No local offsets, chunk verification, bulk frames or user-visible error
paths are removed.

| Reused unique chunks | v1 stock → candidate allocated bytes | v1 stock → candidate wall | bulk stock → candidate wall |
|---|---:|---:|---:|
| 128 | 5,040 → 176 | 1.389 → .093 μs | .720 → .071 μs |
| 16,384 | 524,464 → 176 | 206.9 → .106 μs | 72.2 → .085 μs |
| 131,072 | 4,194,480 → 176 | 1.560 → .000380 ms | .558 → .000277 ms |

Seven rotated warm component comparisons. Very short candidate times
are near timer resolution; avoid claiming a whole-sync speedup. Bulk
stock already avoided queue allocation, but still walked all unique
descriptors. Worker validation keeps the same failure for an invalid
count even when all bytes can be reused.

Four real signed sparse uploads selected a nonzero source offset and
returned its exact bytes across stock and candidate, v1 and bulk. Other
native tests preserve no-op byte counts, mutation refusal and bulk/v1
parity. Initial harness used the old casRead signature; receipt kept.
