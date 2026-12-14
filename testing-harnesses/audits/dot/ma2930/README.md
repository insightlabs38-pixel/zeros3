# MA2930 · Whole-command Repack holdout for authority maintenance

Start each arm from a fresh copy of the same ext4 store, with
12,000 real objects. Hold the qualified MA2923 grouped bundle and
the independent MA2927 close fix constant in all arms. Compare
stock authority upkeep, proportional regroup alone, and regroup
plus counted listing. Choose a real mixed-dead lane by ordinary
object deletion, version pruning and authority retirement, not by
preparing a fake pack index.

| Lane | Actual packs selected → written | Both patches, paired CPU | Paired wall | Alloc bytes |
|---|---:|---:|---:|---:|
| All live | 0 → 0 | 0.910× (5/7 lower) | 0.948× (4/7) | 0.907× (7/7) |
| Partly dead | 13 → 2 | 0.959× (4/7 lower) | 0.977× (4/7) | 0.956× (7/7) |

Ratios are medians of paired stock/candidate ratios. Allocated
bytes fell consistently by 5.28 MB on the median all-live commands
and 3.71 MB on partly dead commands. CPU and elapsed time are mixed;
do not claim comparable percentage wins to the isolated listing.
Regroup-only allocations fell 3.5%/1.9%, but rewrites had slower
paired CPU in five of seven trials. Preserve the independent fixes
and qualify the combined exact release without a wall-speed promise.

The two physical trees, pack/group reports, and 216 signed range
reads were exact. No cold-cache or physical disk traffic claim.
Replay with `bash ma2930/run.sh`.
