# LR877 · Packed cache layout trades individual page touches for sharing

Read the exact verified LR873 container extents and the same build's
optimizer request trace. Of 602 requests, 555 referenced frames
present in the final container. The other 47 are excluded from all
arms; every comparison keeps the same logical frame bytes.

| Layout | File block estimate | Page touches, counting repeats | Sum of distinct pages per scope |
|---|---:|---:|---:|
| Loose files | 1,028,096 B | 834 | 834 |
| Actual compact offsets | 532,480 B | 984 | 617 |
| Pad crossing/large entries | 659,456 B | 834 | 598 |

The compact layout can cost 18% more page touches for isolated reads
even as it lowers distinct pages by 26% across a scope. Aligning
saved just 19 of the 617 distinct compact pages, but added 126,976
bytes. Keep the compact format for further controlled prototypes;
alignment is not justified by a file-block or within-scope metric.
A workload with no page reuse may rank the layouts differently.

This is an address replay, not observed disk reads or latency. Index
warmup is separate (6,945 indexed bytes), and kernel readahead or
device coalescing is not inferred.
