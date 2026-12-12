# MA2280: Transfer lazy paths to the full quiet maintenance pass
Integrated DF82/DF83, 6,144 live loose keys on ext4, actual graph-delta
maintenance passes run under maintMu. Use two identical stock arms and
the path-deferral candidate; time the actual enumeration inside each
pass. Other GC, readback, retire and temporary sweep code is original.
All 27 cases kept a live set, no doomed files, no net reclaimed bytes,
and the preserved live object was restored exactly.

| Contrast | Paired pass CPU | Paired pass wall | Paired enumeration elapsed | Paired allocated bytes |
|--|--:|--:|--:|--:|
| Identical stock B/A | 0.949× | 0.974× | 0.958× | 0.998× |
| Candidate/A | 0.905× | 0.891× | 0.907× | 0.878× |
| Candidate/B | 0.954× | 0.897× | 0.891× | 0.877× |

Nine rotated triplets. Enumeration occupied about 73–74% of full time
for this quiet fixture. Whole allocations fell against both labels in
all nine comparisons, CPU in seven and six pairs. CPU has observable
identical-stock noise; the supported claim is about this actual quiet
ext4 workload, not sustained concurrent foreground throughput or reclaim.
