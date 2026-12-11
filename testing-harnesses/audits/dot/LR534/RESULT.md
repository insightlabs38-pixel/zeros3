# LR534: bounded repack and an allocation-alignment upper bound

Use the [LR533](../LR533/RESULT.md) retention trace, then
compare 20%, 35%, 60% and 100% maximum live-share cutoffs
with dry runs. Apply only the 35% lane and read six exact
signed survivor ranges per cell, after reopen.

| Format and inline cap | Replacement pack bytes | Net pack-file bytes reclaimed | Dead-body bytes on whole 4 KiB ranges |
|---|---:|---:|---:|
| JSON, 64 KiB | 120,150 | 434,780 | 421,888 |
| JSON, 128 KiB | 361,117 | 1,278,177 | 1,265,664 |
| Compact, 64 KiB | 139,640 | 502,998 | 487,424 |
| Compact, 128 KiB | 277,460 | 985,368 | 970,752 |

20% selected none. All three higher cutoffs selected the same
one pack in each cell. The 35% predictions exactly matched
applied pack-file bytes here. At 128 KiB, getting back the
space required writing 3.0× as much replacement data for JSON
or 2.0× for compact. This is not device write amplification.

[DisCoGC, FAST 2026](https://www.usenix.org/system/files/fast26-bian.pdf),
§4.2 motivated the alignment check. We classified records from
real sealed indexes against the live set, coalesced adjacent
unreferenced body spans and counted enclosed 4 KiB blocks. The
last column is a layout upper bound, not a supported operation
or a measurement of physical discard. Existing pack identity
covers those bytes; no pack was punched, no checks were changed.
[MINOS, FAST 2027 prepublication](https://www.usenix.org/system/files/fast27/fast27spring_prepub-guo.pdf)
and [DOGI, FAST 2026](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf)
suggest lifetime grouping, but both depend on predicting invalidation.
ZeroS3 chunk lifetime is set by the last retained reference, not the
first root's apparent expiry. No new placement policy selected.
