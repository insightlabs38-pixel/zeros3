# MA2953 · Measured whole Repack: final portfolio vs MA2931

This is a direct isolated-binary comparison of qualified MA2952
against the earlier qualified MA2931 bundle on the same closed DF91
source. Both ran whole offline Repack, reopening the same native
ext4 seed. The second lane had actual tombs, pruned history, and
live records rewritten from 13 inputs to two output packs.

| 12,000-object fixture | Alloc bytes | CPU | Elapsed |
|---|---:|---:|---:|
| All live, no packs rewritten | 0.831× (7/7 lower) | 0.923× (5/7) | 0.906× (5/7) |
| Partly dead, 13→2 packs | 0.911× (7/7 lower) | 1.003× (3/7) | 0.997× (4/7) |

Ratios are medians of seven interleaved pairs, not ratios of two
independent medians. The robust gain is allocation, 16.9% and 8.9%
beyond MA2931. The partly-dead rewrite was essentially at parity
in CPU and elapsed time; do not extrapolate the all-live timing.

All 28 tests preserved complete compared reports and physical
pack/group trees; all 144 signed survivor responses matched.
The compared inputs were already grouped; this does not measure
legacy co-resident headroom, HTTP throughput, or cold media.
Replay: `bash ma2953/run.sh`.
