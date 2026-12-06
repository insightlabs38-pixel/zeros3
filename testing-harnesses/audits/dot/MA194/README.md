# MA194: Rotate for the bytes actually appended
**Selected.** Raw segment batching used to reserve scratch and check
hard rotation using all submitted bytes, before deduplicating the
batch. It now preserves the same exact presence/order decisions, sizes
only accepted records, and still rotates at the original hard/soft
limits. Non-duplicates are appended in the same order; fsync, digest,
descriptor publication and visibility checks are unchanged.

| Actual ext4 batch control, P2 | Allocation MiB before → after | Rolls before → after |
|---|---:|---:|
| 1 MiB target, all known | 2.01 → <0.001 | 1 → 0 |
| 1 MiB target, one fresh record | 3.03 → 0.072 | 1 → 0 |
| 32 MiB stock target, all known | 1.51 → <0.001 | 0 → 0 |
| 32 MiB stock target, all fresh | 1.52 → 1.52 | 0 → 0 |
| True hard-limit crossing, 12 fresh | 2.54 → 1.79 | 2 → 2 |

Each row is 18 samples per build in an independent reversed-order
run. The stock fresh lane is 2.96→2.99 ms; don't claim a default
traffic speedup. At the small 1 MiB target, avoiding an unnecessary
rotation changed the one-fresh fixture from two final packs to one.
Normal stock targets rarely hit the estimated hard limit from shared
bytes alone; their measured win is the avoidable reservation on
duplicate-heavy cold scratch. Segment creation on an empty store is
not changed.

The four-way prototype isolated lazy allocation, exact sizing and
exact rotation. Only the final combination is selected. All native
reads and aggregate body SHA matched despite the intended physical
pack-boundary differences. A direct test checks both 0/1 fresh records
and a real hard-limit crossing, and native race and build tests passed.
[Reproduction](REPRODUCE.md).
