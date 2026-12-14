# MA2985 · Compact root ordinals substantially reduce snapshot-query work

Keep the existing immutable root snapshots. Record only int32
manifest ordinals instead of copying each root name, ID and
descriptor into another array. Signed loopback queries at two
scales, six interleaved triples and real A/A control; all 72
full responses matched. The candidate also passed DF93's
existing direct, concurrent, varied-layout and damaged-manifest
oracles. Decoder work, byte verification and root identity
semantics are unchanged.

| Current keys × snapshots | Allocation, shared / rare | CPU, shared / rare | Elapsed, shared / rare |
|---|---:|---:|---:|
| 2,048 × 4 | 0.487× / 0.480× | 0.604× / 0.603× | 0.626× / 0.619× |
| 8,192 × 8 | 0.267× / 0.255× | 0.539× / 0.443× | 0.588× / 0.513× |

All allocation and CPU pairs improved. The 8k case ranged
from 9 exactly counted roots to 2,371. This is the signed
reachability query, not GET or full-store physical storage.
MA2986 qualifies the clean source, and MA2987 checks a
snapshot-light and wide-multi-chunk scale holdout.
