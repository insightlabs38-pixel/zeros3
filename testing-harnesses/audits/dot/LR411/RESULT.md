# LR411: cost-aware admission under a tight charged cap

At 2 MiB, two-use admission weighted by available segment count protected a wide recipe instead of swapping it at each small-file encounter. Seven fixture roots, three rotated native rounds per lane; exact bytes, digest identity, backing-cap accounting and physical fetch statistics matched.

| 96-read workload | LRU hits / evictions | Segment-aware hits / evictions | CPU ratio at segment-aware vs uncached |
|---|---:|---:|---:|
| Mixed round robin | 0 / 92 | 70 / 0 | 0.91× |
| Wide pair + small reads | 15 / 80 | 47 / 1 | 0.74× |
| Scan and return | 1 / 94 | 48 / 0 | 0.80× |
| Corrected skew | 81 / 9 | 82 / 0 | 0.41× |
| Hot-root shift | 78 / 14 | 57 / 1 | 0.60× (LRU 0.52×) |

Neither policy can reuse one-pass reads; segment admission retains nothing on that control. Measured parse-CPU weighting was less stable on the mixed case (22 hits, 57 evictions). Cost-aware admission addresses the tight-budget churn, not every trace. Shift lag suggests a short repeat-recency override, screened in LR412; production cache and HTTP attribution must be evaluated separately.
