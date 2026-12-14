# MA2966 · Recheck the tight-limit trade-off after both writers improve

Both arms used validation-only parsing and call-local scratch.
At 16,384 many-piece rows, native ext4, five interleaved pairs per
Go budget, output trees, reports, 105 syncs and 96 signed ranges
all matched. Sampled live-heap delta was 60.73→4.23 MB; these are
post-GC samples, not process RSS or a guarantee.

| Go soft limit | Direct bounded vs retained CPU | Elapsed | Median GC cycles |
|---|---:|---:|---:|
| 64 MiB | 0.384× (5/5 lower) | 0.622× (3/5 lower) | 284→8 |
| 3 GiB | 1.529× (1/5 lower) | 1.371× (2/5 lower) | 6→8 |

Direct bounded allocation was 0.557× in both limits, but it used
more allocations by count and reread files. Compared within each
budget instead of carrying forward MA2958 timing, the CPU niche
persists after the current writer improved. Keep the default
retained writer and retain two-pass as a constrained prototype.
Reproduce with `bash ma2966/run.sh`.
