# LR796: native sparse verification alignment

Use the bounded weighted match solver from [LR795](../lr795/README.md)
instead of the dense table from [LR794](../lr794/README.md). The
incumbent cache policy is unchanged. Two streams keep their own
read order. An excessive match count takes an explicit fallback.

All four actual ingested archive layouts gave the same optimal
match weight as dense DP. At 64 MiB the sparse candidate preserved
the two-rotation result: 1,385 reads / 181.60 MB stored-byte estimate,
versus 1,921 / 261.26 MB stock. Both original object digests were
recomputed. Other pressure/control cases preserve their prior counts.

| Planner-only control | Dense table | Sparse |
|---|---:|---:|
| Sparse 1,500-row rotation | 5.45 ms / 18.06 MB | 0.19 ms / 0.195 MB |
| 800-row repeated keys | 1.26 ms / 5.15 MB | 0.70 ms / 1.14 MB |

Five-run medians; allocations are total allocated bytes, not
peak process memory. These benchmarks isolate the solver. The
real two-rotation case considered 1,446 matches rather than a
1,731,856-cell table. No default scheduling change. The next
gate measures planning plus actual verification reads together.

Dense and sparse had identical read counts, indexed stored bytes
and peak retained bytes at all 16 real case/budget points. Both focused
checks, including real digest verification, passed under race.
