# MA1700 | Reused verdict block and sparse carry do not justify a new GC default

Prototype a single reusable verdict block with transient carry for manifests referenced after their initial block. The keep-verdict mode and dense cross-block-duplicate case use the incumbent flat pointer slice. No root, merge order, issue or manifest verification changes. Tested stock's natural block size across 35,072 roots, sparse cross-block repeated snapshot roots with small test blocks, and a many-repeat fallback. All 30 GC reports and 30 independently signed survivors match.

| Lane | Allocated B, incumbent → block | Median CPU |
|---|---:|---:|
| 35,072 actual roots / 32,768 block | 60,944,248 → 60,919,176 | 121.91 → 114.33 ms |
| Sparse cross-block repeats | 12,572,288 → 12,518,744 | 23.18 → 24.91 ms |
| Many-repeat fallback | 15,202,832 → 15,202,360 | 28.46 → 32.67 ms |

Natural fixture saving is only 25 KiB of cumulative allocation; sparse repeats save about 54 KiB and spend CPU. The cutoff also requires an extra full reference-count pass for the fallback. Keep it as a documented direction for million-root RSS evidence, not a production patch today. No unsupported extrapolation of this scan count to large deployments.
