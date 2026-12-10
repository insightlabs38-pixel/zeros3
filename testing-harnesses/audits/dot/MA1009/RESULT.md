# MA1009: target membership cuts bit-patch preparation work without changing a program

All 72 planner runs produced **the exact same root record, selected source positions and frame programs** as stock, and restored every target byte. The candidate only skips seed keys the target can never ask for. Positive filter matches retain the full usual key and first/latest source candidates; encodes still verify actual source bits.

| Input cohort | Stock → two-probe CPU, paired | Stock → candidate allocation, median |
| --- | ---: | ---: |
| jq public release pair | 0.187× | 79.29 → 12.36 MB |
| nginx public release pair | 0.189× | 79.40 → 8.20 MB |
| Shifted high-overlap control | 0.249× | 37.86 → 8.30 MB |

At a separate post-GC stop with just the indexed source map retained, jq fell **75.66 → 4.47 MB** and the shifted control **37.83 → 4.75 MB**. These are scoped heap and planner measurements, not file size, pack space or service latency. A/A CPU paired ratios were 1.03–1.10×. Exact-set membership needed a larger temporary set and did not consistently improve CPU; one-probe allocation was higher, and adaptive extra map reservation hurt the high-overlap control.

Advance the simple fixed-capacity two-probe design to independent holdout. Test a different large release family, dense stored gzip and small objects before qualifying; do not change the filter format or default because it has no serialized representation. Preserve the full exact membership proof for any selected patch.
