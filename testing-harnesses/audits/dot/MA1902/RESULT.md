# MA1902: Stream large tombstone writes through the existing durability sequence

This is a writer follow-up to MA55's read-only work. Four rotated
repeats per size; identical bytes, report hash, count and round-trip IDs
after writes through temp, sync, close and rename. Table covers durable
file creation/replacement only, not the full index generation.

| IDs | Allocated, original / 16 KiB / 64 KiB | Wall per write, same order |
|---|---:|---:|
| 32 | 1.96 / 2.36 / 2.36 kB | 1.03 / 0.77 / 0.71 ms |
| 4,096 | 18.22 / 18.62 / 18.62 kB | 0.81 / 0.82 / 0.72 ms |
| 524,288 | 2.10 MB / 18.65 kB / 67.80 kB | 4.31 / 4.31 / 6.08 ms |

The 16 KiB prototype is a large-write allocation improvement, not a
latency claim. Keep the ordinary writer for small files. Stage directory
sync and manifest publication must remain unchanged in qualification.
