# LR542 | Namespace scan admission under a small verified-page cache

The FAST '27 preprint [TreePass](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-yang.pdf) carries access and compaction signals across copy-on-write page changes and treats weakly accessed subtrees differently; its direct-I/O writeback mechanism does not transfer to immutable, clean namespace pages. [StreamCache](https://www.usenix.org/system/files/atc24-li-zhiyue.pdf) separates sequential stream tracking and reclaim from ordinary reuse in XFS. These motivate testing a much narrower idea: late iterator misses need not enter the same verified-page cache that serves point lookups. Immutable page verification and output are unchanged.

Native test: pinned DF77/78, 24,576 valid objects, 138 actual persisted namespace pages, 1 MiB configured cache. Compare stock admit-all, first-page-only and first-four-pages-only admission. All 63 exact row/payload digests and 126 signed object/list controls matched. These are file page-read calls, not device reads.

| Workload | Median scan reads, stock / first 1 / first 4 | Following point misses |
|---|---:|---:|
| Whole scan followed by hot lookups | 138 / 124 / 127 | 25 / 25 / 25 |
| Three fitting 3,072-row passes | 46 / 52 / 46 | 25 / 25 / 25 |
| Three narrow 1,024-row passes | 15 / 19 / 13 | 28 / 25 / 27 |

Admission reduced whole-scan reads and allocation, but did not reduce follow-on point misses in that lane. One-page admission worsened repeated scan work. Cache sharding and hot-set capacity are confounds; LR543 explicitly calibrates a fitting hotspot before the scan and adds bounded second-touch admission. No default claim from this native screen.
