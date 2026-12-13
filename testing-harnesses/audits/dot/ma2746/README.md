# MA2746: isolate victim ordering and deciding-tomb lookups

The repaired healthy-group fixture has 384 unchanged groups. On
32 no-op checks, pointer-sort-only (sort victims, not every group)
cut per-run allocation 271 KB→6.7 KB and median CPU to 0.206×,
all six pairs lower. This is not a general success: across 64
real grouped histories, the pointer-sort arm was 1.127× elapsed
with seven of eight losses on the sparse-history lane.

Reading older-group lists only for deciding tombs was near
neutral in the dense lane. Combining it with pointer sort was
0.917× sparse elapsed (eight wins) and 0.960× dense (six wins),
but preserve results rather than selecting pointer sort
independently. All final group files/reports/winners and tombs
matched by fixture. Next compare ordered victim **sequence IDs**,
which avoid pointer dereferences during sorting.

The initial nominally healthy test separately found 255 rewrites
on 256 groups despite no obsolete records. Its smaller frame
size made seal overhead dominate the current utilization ratio.
See the saved first attempt; the wider healthy fixture genuinely
does no compaction. MA2750 isolates this reproducible case.
