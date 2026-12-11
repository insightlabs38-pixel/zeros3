# MA1314: streaming lowers actual apply boundary heap at production frame size

Exact MA1312 engine, 768 checkpointed keys and 34,560 selected versions,
six real frames using the production 256 KiB target. Compare buffered
and streaming actual applies on separately copied identical roots.
All twelve apps matched the complete result, grown durable journal
SHA and reopened survivors.

| Real first-frame boundary | Buffered | Streaming |
|---|---:|---:|
| Additional live Go heap after two GCs | 1,888,048 B | 724,592 B |
| Ordinary median whole apply, four pairs | 39.81 ms | 40.52 ms |
| Ordinary median allocated B per apply | 38,019,152 B | 39,204,664 B |

Both GC-calibrated pairs reproduced the same heap number per arm,
using both orders. Those pairs are excluded from ordinary time and
allocation metrics. Only two of four ordinary pairs favored streaming
elapsed time. The visitor saves about 1.16 MB at the real boundary
but allocates about 1.19 MB more over the measured full apply. That
is a memory-lifetime tradeoff, not a throughput or peak/RSS reduction
claim. Keep the qualified streaming path as a memory-sensitive
alternative rather than a universal default.
