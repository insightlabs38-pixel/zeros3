# LR287 complete: whole/block sharing mostly misses successive release snapshots
**1,213,250** exact modeled reference checks across 30 conditions, reconstructing ordered rows and independently confirming the logical counts after deleting any one snapshot. Identical duplicate controls show that sharing could work: conservative late repeated-vector memory drops roughly 34% on curl and 50% on nginx. But actual successive releases differ enough to invalidate uniform block sharing.

| Successive release family | Old canonical root bytes | Best conservative result |
| --- | ---: | ---: |
| curl (4 releases) | 837,936 | 836,856 (key-anchor, saves 0.13%) |
| Lua (4 releases) | 14,400 | 14,752 (grows 2.44%) |
| nginx held-out (2 releases) | 48,000 | 39,504 (fixed32, saves 17.7%) |

Fixed32 increases curl and Lua measured model bytes, so nginx alone does not justify a shared native block structure. Scene lengths and changed content shift neighboring IDs. [Complete geometry](model.tsv). Data are authentic regular source members, with stable manifest identity simulated only for unchanged paths/body across adjacent release archives. Storage/I/O/runtime are not measured. Next price row-level ordinals and expiry/death explicitly rather than optimizing duplicate controls.
