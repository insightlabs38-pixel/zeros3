# LR327: exact dictionary demand is sparse for some roots, dense for the tail

Traced all four native LZRC read sites: previous byte for literal context, matched literal reference, short repeat and long match. Every declared dependency set reproduces the original decoded bytes after poisoning its complement (same dictionary extent), across three page widths, 610 roots, two repetitions. This is byte-dependency evidence, not a sparse-memory decoder.

Changed curl's actual 524,296 B dictionary encodes to 115,568 B whole:

| Page bytes | Median / p95 demanded compressed bytes | Median / p95 distinct runs | Model storage total incl. indexes and page list |
|---:|---:|---:|---:|
| 1,024 | 21,400 / 139,976 | 27 / 89 | 424,204 |
| 4,096 | 40,151 / 155,994 | 16 / 26 | 346,338 |
| 16,384 | 80,409 / 148,532 | 6 / 8 | 308,112 |

Whole component model is 271,605 B; native changed-root payload is 352,909 B. At 16 KiB the sliced model stays below that native **payload** denominator, but its tail loads more than the original whole component and requires more independent ranges. For broad curl and nginx, even median slice bytes exceeded their small whole component for every page size. Split-component framing, physical allocation, lazy decoding, and actual signed remote latency remain untested. [LR328](../LR328/RESULT.md) puts a first-order price on extra requests; [LR329](../LR329/RESULT.md) checks retention.

Mechanism context: [Prammer et al., CIDR 2025](https://www.vldb.org/cidrdb/papers/2025/p19-prammer.pdf), §3, evaluates the tradeoff between smaller access partitions and larger compression blocks with global dictionaries in column stores. That motivates decoupling models, not importing their tabular compression ratios into this object workload.
