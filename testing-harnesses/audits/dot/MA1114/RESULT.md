# MA1114: SST projection admits the wide pair at a 4 MiB shared cap

**Keep the experiment and qualify a non-reflective version separately.** Normal and race each verified 1,080 signed 4 KiB ranges (one-wide and three-object controls, three rotations, duplicated disabled arms), with Verify bypass. Same files, cap and per-entry limit of 1 MiB. Sparse prefix stride 32. Relative to no typed memo (medians):

| SST mix | Full typed hits / 36 | Compact hits / 36 | Compact CPU | Compact allocation |
|---|---:|---:|---:|---:|
| One wide | 0 | 35 | 0.33× | 0.22× |
| Two wide + narrow LZ4HC | 11 | 33 | 0.43× | 0.34× |

The full layout rejected 36/36 and 24/25 admissions respectively. It used ~1.15× CPU on the three-object trace; do not use this number as a pure full-layout cost because the prototype's alias-aware reflection accounting runs on every failed admission. Compact charged 807,736 B for the wide plane, or 1,635,808 B across all three; total with other entries was 3,322,676 B. This is SST within its own three-object mix, not evidence the same improvement holds when Parquet competes for the cap. Keep the old clean patch separate. Fixture pins, exact code and focused/race receipts are included.
