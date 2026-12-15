# LR907: First signed writes of full OpenWrt release images

Every timed upload used a new empty ZeroS3 store. The first
chunk was absent; all 48 ordinary and 16 race uploads exercised
the actual pipeline and returned exact signed readback/ETag
and chunk digests. Deep reopen verification ran on the first
round and physical allocation was recorded before that verify.
Body acquisition and signing are outside the timed interval.
These are fresh-store runs, not cold host cache.

| Input | Stock ms | 2/8 | 4/8 | Stock repeat | Allocated file bytes, all arms |
|---|---:|---:|---:|---:|---:|
| Ext4 raw | 283.23 | 247.01 | 230.01 | 326.55 | 32,509,952 |
| Ext4 gzip | 37.59 | 39.38 | 38.21 | 37.45 | 13,873,152 |
| SquashFS raw | 242.92 | 213.92 | 207.50 | 243.43 | 13,623,296 |
| SquashFS gzip | 34.29 | 35.89 | 35.20 | 34.34 | 12,550,144 |

The 4/8 candidate beat both stock controls in every paired
raw-image round, but gzip controls favored stock overall.
No storage size or format improvement. [LR908](../lr908/PLAN.md)
uses a separately compiled true stock dispatch to rule out an
artifact from the experimental function-valued branch.
No default adopter recommendation yet.

[Normal](raw/focus.log) · [Race](raw/race.log) · [Inputs](raw/input-receipt.jsonl)
