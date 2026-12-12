# LR605: Measure raw window growth separately from active capacity

DF79, test-only MA1828 with MA1832's 1 MiB minimum. Compare two rotated
fresh-process pairs per record layout, all Go source-derived. 768 input
records, 576 carried per run. Every pair retained exact output byte counts
and all 36 signed post-reopen ranges matched.

| Records | Verify-only total allocated | Stage reuse total allocated | Window allocations / peak owned capacity |
|---|---:|---:|---:|
| 8 KiB | 9.78 MB | 9.90 MB | 0 / 0 |
| Mixed 8, 32, 64, 128, 256 KiB | 66.20 MB | 36.73 MB | 32.00 / 12.96 MB |
| 256 KiB | 160.05 MB | 21.27 MB | 16.78 / 16.78 MB |

The short-window gate did not allocate a slab. Uniform 256 KiB data had
87% lower total allocated bytes; the mixed lane had 45% lower, but the same
two slots repeatedly grew (32.0 MB cumulatively). The latter suggests a
separate capacity-growth experiment, not a larger fixed default.
Peak owned capacity excludes garbage previously replaced by growth.
RSS baselines varied and elapsed-time pairs disagreed; neither establishes
a general throughput or peak-RSS gain.

Reproduce via the included test and launcher with MA1828-generated source,
the signed test fixture and LR596 corpus on ext4. The launcher installs
only the 1 MiB test gate and records actual slot capacity.
