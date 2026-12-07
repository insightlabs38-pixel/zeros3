# MA468: recipe parsing dominates sparse reads of wide native Parquet
**A real amortization target, not a measured cache patch.** The actual canonical split parser ran for each 4 KiB read; compare it with the same validated recipe already parsed, the same in-memory declared components and the identical byte result. Eleven original or bounded generated inputs were exact at four positions. The 2,048-column structured admission guard rejected the transform; ordinary object puts/reads still preserved all 1,183,853 bytes.

| Fixture | Per-read parse + reconstruct | Already parsed |
|---|---:|---:|
| Generated 16 columns | 30.4 µs / 31,328 allocated B | 18.3 µs / 16,960 allocated B |
| Generated 128 columns | 205.5 µs / 128,432 allocated B | 23.1 µs / 18,832 allocated B |
| Generated 1,024 columns | 487.1 µs / 888,224 allocated B | 18.8 µs / 16,512 allocated B |
| Real Parquet with smaller row groups | 341.3 µs / 281,153 allocated B | 247.4 µs / 241,472 allocated B |

Go 1.27.0, medians of three native runs, one worker. These are exact compressed-byte latency/allocated-byte receipts without storage or HTTP latency, not page-index predicate results, cache-retained bytes or a production latency guarantee. Narrow real-file timing was mixed; do not add a cache everywhere. [Paper transfer, generator and bounds](WIDE.md); exact source f7457e63858b14944bea2dc6f0009405c4c3f916b2a15fd878e0ab8d0acaa620 plus test-only harness. [MA471](../MA471/PLAN.md) now tests a bounded independent owned cache on the real authenticated component route.
