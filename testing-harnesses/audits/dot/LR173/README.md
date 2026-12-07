# LR173: page width trades remote traffic against request count

**LIMITED, keep 16 KiB cache geometry.** Capture 436 exact demand ranges from two native offloaded stores, then replay the recorded requests through a bounded, sequential page LRU. Compare page widths on identical demand and room, not after changing the upstream object's layout. Ranges come from verified logical reads, but payload geometry here is what the remote cached reader sees before it chooses pages.

| Logical caller, 64 MiB LRU | 4 KiB: simulated GETs / MB | 16 KiB incumbent | 32 KiB |
|---|---:|---:|---:|
| 4 KiB | 118 / 6.08 | 117 / 6.63 | 115 / 8.04 |
| 16 KiB | 125 / 6.78 | 119 / 7.36 | 110 / 8.70 |
| 64 KiB | 161 / 12.17 | 158 / 12.76 | 152 / 14.06 |
| Whole object | 22 / 17.22 | 22 / 17.30 | 22 / 17.44 |

Among the 113 observed cached 4 KiB-lane calls, a 4 KiB page would hold only 3 ranges within one page versus 48 at the incumbent. Smaller pages are not the same as smaller caller bytes, because the engine requests compressed record spans. Larger pages reduce calls in the medium range but spend more bytes. At an assumed 100 MB/s serial transfer, 32 KiB needs to save about 7 ms of per-call cost to break even versus 16 KiB in the 4 KiB lane alone; actual latency, overlap and request fees were not measured.

Fresh simulated LRU starts at each panel, including panels from the native repeat pass. No assumption that simulation matches actual GET count; provider parallelism, read-ahead, disk persistence, upper decoded-cache reuse and cache file migration are not modeled. Per-capacity controls are under raw/. No engine change. [Sources](SOURCES.md) · [Reproduction](REPRODUCE.md).
