# MA500: remove the buffer on known in-memory Zstd units
**Scoped allocation improvement, not selected.** 8,640 exact native 4 KiB reads, mirrored processes with ordinary GC, three fixed input files × middle/tail. Unlike the MA494 profile, the benchmark timer excludes producer setup; process CPU and elapsed times are both retained. The replay candidate and generic path yield identical nine fixture outputs and exact native recipe identities.

| Fixed native read | Baseline → candidate B/op | Process CPU deltas across matched pairs |
|---|---:|---:|
| 16 / Zstd middle | 3,254,201 → 3,188,576 | −65.5%, −1.1% |
| 16 / Zstd tail | 453,174 → 384,514 | +7.1%, −10.4% |
| 128 / Zstd middle | 682,596 → 617,710 | −18.8%, −19.8% |
| 128 / Zstd tail | 478,871 → 481,124 | +1.3%, +79.5% |
| 128 / plain middle | 487,308 → 486,181 | +20.7%, +15.0% |
| 128 / plain tail | 448,789 → 446,161 | −5.0%, +45.5% |

The 128 Zstd middle case repeatedly saves ~65 KiB and two allocations; 16 short tail also saves volume. The timing controls (including a plain branch that never does this Zstd replay, and a tail branch with equal allocation counts) move enough that this session cannot justify a deployment-wide speed claim. Preserve the exact patch; retest on matched placebo after the larger independent MA502 model/history intervention, and do not infer additive percentages.

[Recompute](code/summarize_physical_zone.py) · [Summary TSV](raw/summary.tsv) · [Raw](raw). The Go benchmark helper in this directory supersedes MA494's profiling-only copy for process CPU.
