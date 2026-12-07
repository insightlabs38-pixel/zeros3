# LR269: random advice only helps one measured clustered block-size regime

30 mirrored exact pairs, six geometries, one owned ext4 inode 64 MiB. Every returned byte matched. POSIX_FADV_RANDOM is not a generally faster policy. Median paired wall is relative to ordinary descriptor policy.

| Pattern and unit | Normal → random accounted bytes (median per 128 reads) | Wall ratio |
| --- | ---: | ---: |
| Adjacent 4 KiB | 1,875,968 → 524,288 | 11.40× |
| Adjacent 64 KiB | 20,381,696 → 8,388,608 | 2.09× |
| Four-at-a-time staircase 4 KiB | 2,621,440 → 524,288 | 2.11× |
| Four-at-a-time staircase 64 KiB | 43,581,440 → 8,388,608 | **0.34×** |
| Dispersed 4 KiB | 524,288 → 524,288 | 1.17× |
| Dispersed 64 KiB | 8,519,680 → 8,388,608 | 1.02× |

Staircase 64 KiB won bytes and wall in every pair. At 4 KiB the same strategy reduced accounting by 80% but took twice as long. These are synthetic extents, not actual ZeroS3 placement or remote I/O. This rules out blanket random advice and justifies one [native contrast](../LR270/PLAN.md).
