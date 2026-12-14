# MA2935 · Reuse large sorted authority rosters in reachability

Beyond the already optimized MA2929 listing, remove the duplicate
hash table and second sort inside reachability. Read the original
sorted digest slice and, for large input, fence each first-byte range.
This adds 257 int offsets, allocated only on the large path.
Use actual ext4 object roots/authority bodies, including 1,024
orphan records produced by genuine namespace/history pruning.

| Real roster shape | Fenced allocation vs stock | Fenced paired CPU | Fenced paired wall |
|---|---:|---:|---:|
| 8,192 live | 0.924× (7/7 lower) | 0.804× (6/7) | 0.783× (6/7) |
| 5,120 live + 1,024 orphan | 0.931× (7/7) | 0.819× (6/7) | 0.843× (7/7) |
| 48 authority + 8,144 ordinary roots | ~1.000× | 1.144× (2/7) | 1.163× (3/7) |

Large-roster reserve removed 2.28 MB/1.47 MB of median allocation
in the whole warm reachability scan. Plain binary search was also
positive on large input, but not consistently on lean input. This
experiment's lean fenced arm took the unfenced lookup; retain the
original small-roster path rather than extrapolating that timing.
All 324 exact signed ranges, full chunk references/lengths, sorted
live/orphan digests, and ext4 trees matched. Not a Verify/Repack or
cold-disk speed claim. MA2938 qualifies only the large-list gate.
Reproduce with `bash ma2935/run.sh`.
