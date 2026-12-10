# LR422: root charges exceed parsed retained heap in six layouts

**EFFECTIVE as an accounting diagnosis, not a replacement policy.** Stock DF67/68, engine blob `69fe59f69f83f946e624d04e9aa0627115785280`, Go 1.27.0 Linux amd64. Validated serialized roots are parsed into 640 independent retained objects per sample; subtract the pre-parse GC baseline. Three samples per shape. Regional keep-alive ensures the measured roots stay live. Main root decoder and descriptor representations are unchanged. [Sources](SOURCES.md).

| Descriptors × refs | Current charge | Parsed live median | Scannable median | Allocated median |
|---:|---:|---:|---:|---:|
| 1×8 | 3,068 B | 960 B | 561 B | 984 B |
| 1×128 | 27,506 B | 6,608 B | 562 B | 6,624 B |
| 4×32 | 28,148 B | 6,544 B | 753 B | 6,592 B |
| 32×4 | 34,970 B | 11,096 B | 4,911 B | 13,896 B |
| 64×2 | 41,882 B | 16,344 B | 9,621 B | 22,120 B |
| 32×32 | 216,986 B | 51,032 B | 4,911 B | 53,832 B |

The old charge is 2.56–4.30× this isolated live-heap estimate. For the one-descriptor calibration, MA1127's actual signed root used a slightly longer manifest ID, so its true charge was 27,530 B. Equal ref counts can have very different scanning cost: one 128-ref descriptor scans about 562 B, while 64 two-ref descriptors scan about 9.6 KB. Do not fit a universal wire multiplier from the first shape. Runtime measurements exclude the service's concurrent working set, cache map/FIFO overhead, OS pages, fragmentation and non-heap memory. No claim about whole-store RSS, latency or a production memory bound.

Next gate: if MA1128 shows real root traffic displacing useful typed state, test a conservative capacity-based charge **only** for the measured large single-descriptor family so map-shape assumptions stay narrow. Use the stock heuristic for every other family, preserve per-entry cap and FIFO, compare hit rates and live heap with exact source bytes, and require headroom beyond the measured parser allocation.
