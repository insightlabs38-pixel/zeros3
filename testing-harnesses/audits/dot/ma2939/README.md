# MA2939 · Merge completed authority-mark metadata; hold the path stack

On the same qualified MA2929 listing, replace three maps with one
mapping from digest to successful depth. Distinguish the separate
fixed-depth exact cycle stack. Preserve graph traversal, fault
ordering and mark-before-observe behavior. The original map-call
seam stays available to existing callers.

| Native ext4 fixture | Merged allocation | Merged paired CPU |
|---|---:|---:|
| 8,192 live | 0.905× (7/7 lower) | 0.873× (7/7) |
| 5,120 live + 1,024 orphan | 0.935× (7/7) | 0.860× (5/7) |
| 48 authorities + 8,144 ordinary roots | 0.999× | 0.975× (5/7) |

The isolated fixed path stack gave no useful allocation reduction
and was slower on the median in all three lanes. Do not include
it by default. All 432 signed responses, sorted native rosters
and tested chunk references matched, and the added delta-reclaim
and two graph lifecycle controls passed. MA2944 checks whether
one typed completed-size/depth map can also avoid per-node heap
summaries; this experimental result is not a stamped patch.
Reproduce: `bash ma2939/run.sh`.
