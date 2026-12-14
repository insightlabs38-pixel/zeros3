# MA2958 · Bounded regroup earns a low-memory niche

16,384 valid many-piece legacy records, 54.84 MB serialized,
native ext4. Each of four untimed heap arms used 27 post-GC
samples; timing used separate five-pair lanes. Same 105 synced
groups, output tree, reports and 96 exact signed ranges.

| Go soft limit | Direct two-pass CPU / wall | GC cycles, medians | Sampled heap delta |
|---|---:|---:|---:|
| 64 MiB | 0.373× / 0.602× (both 5/5) | 372 → 77 | 59.49 → 2.99 MB |
| 3 GiB | 1.126× / 1.232× (1/5 and 0/5) | 23 → 78 | 59.49 → 2.99 MB |

Cumulative allocations dropped 7.8% in all ten pairs. This is a
real CPU/elapsed win under one Go budget and a clear elapsed
regression at the reference budget, not an argument for a default.
The Go limit is soft, the heap delta is above the pre-regroup
baseline, and the underlying ext4 was not a cold-media test.
See the [Go GC guide](https://go.dev/doc/gc-guide#Memory_limit).
The cases are intentionally many-piece and do not establish
frequency in real migration inventories.

Use `bash ma2958/run.sh` in the recovery worktree. The compiler
input is the exact qualified legacy-scratch baseline plus the two
prototype transforms; raw native and paired summaries are included.
