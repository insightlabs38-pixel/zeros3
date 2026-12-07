# MA498: physical 4 KiB range allocations fall without larger-output change
**Allocation result confirmed; CPU mixed, not yet selected.** MA479 vs only MA497, mirrored processes, three named actual DuckDB Parquet files in a scratch store. 4,392 measured ranges in the size sweep and 15,360 separate MA492 continuity reads; all exact. The original 561-column Zstd policy exclusion is unchanged.

| Physical 4 KiB range | Baseline → short allocation hint (B/op) | Two CPU ratio deltas |
|---|---:|---:|
| 16 columns plain | 453,459 → 201,041 | +56.3%, −8.8% |
| 128 columns Zstd body | 6,359,931 → 6,096,233 | −11.7%, ~0% |
| 561 columns plain | 1,018,277 → 757,431 | +5.7%, −24.5% |

A 1-byte read saves ~261–270 kB across shapes; 64 KiB reads save roughly the expected 192 KiB. At 256 KiB−1/256 KiB/512 KiB and whole, allocations barely move, as required. The Zstd case has a large unrelated replay cost; do not generalize CPU from this initial experiment. Dedicated writer checks confirmed same packet publication/error behavior, but forward stack and broader race paths still qualify in MA501. [Source to recompute](code/summarize_stream_sizes.py), [receipt table](raw/summary.tsv), [full logs](raw).
