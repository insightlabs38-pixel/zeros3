# MA488: avoid copying the optional layout in Parquet replay
**Measured and scoped, not selected.** Four mirrored physical processes plus two fixed-work reference processes compare exact canonical, optional-value MA486 and read-only optional-pointer MA488. Each source has 14 groups of 24 byte-checked reads at each width, 3,024 exact reads across the variants, with no GC inside the group.

| Columns | Canonical → value → pointer CPU/group (µs) | Allocated B/op, canonical → either |
|---|---:|---:|
| 16 | 66.98 → 79.96 → 55.75 | 311,965 → 308,893 |
| 128 | 103.73 → 124.75 → 96.71 | 394,029 → 377,645 |
| 1,024 | 369.69 → 403.77 → 389.54 | 1,049,557 → 910,293 |

The pointer version retains 139,264 B (13.27%) lower allocations at width 1,024, but the wide CPU median is 5.37% higher than canonical in this specific no-GC comparison. [MA489](../MA489/RESULT.md) measures same-binary labeling drift; [MA490](../MA490/RESULT.md) measures normal GC. Seventeen recipe SHA-256 receipts are identical across all three sources. Focused native tests, targeted race, vet and standalone build passed. The producer guard was regenerated, not bypassed.

Long receipts in `raw/` use `base64 -d file.gz.b64 | gzip -dc`.
