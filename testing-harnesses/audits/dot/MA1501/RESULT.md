# MA1501: qualify constant-time exact remote read-index recency

Replace index-cache slice scans and suffix moves with an intrusive two-way queue. Entries still move to MRU under the same mutex; insertion, wire-byte charging, the oversized-entry exception and oldest-first eviction are unchanged. Unlinked entries clear their links and key, so a reader retaining an already-evicted index does not hold the queue alive. The row representation remains the DF71/72 incumbent: this is independent of MA1499's compact projection.

Real sidecar bytes from a native raw pack populated the actual cache via its complete normal index verification path. On the prefilled cache compare three alternated compiled brackets. Every timed window retained the expected index identity; table-building and file I/O were untimed. GOMAXPROCS=2, benchmark parallel factors 1/4 (2/8 goroutines).

| Native cache hit benchmark | Stock | Linked |
|---|---:|---:|
| 32, mixed offsets, 8 goroutines | 76.5 ns | 77.6 ns |
| 1,024, uniform, 8 goroutines | 1,866 ns | 102 ns |
| 4,169, uniform, 8 goroutines | 19.90 µs | 116 ns |
| 4,169, bursts, 8 goroutines | 22.78 µs | 70 ns |

The smallest high-contention uniform lane was effectively tied; the large lanes avoid a linear scan and are deliberately near the resident capacity. This is real cache lookup time, not S3, HTTP, or device latency. Both hit variants allocated zero.

Five normal and race tests passed, including exact order and detaching victims under pressure at 6,026 verified keys, 320 concurrent exact hits in each mode, all three local in-process remote span layouts, and unchanged producer keys. Both Linux builds passed; zero-fuzz apply reproduced tested sources. Two existing test files only change their cache reset helper.

Patch: [remote-read-index-linked-lru-df7172.patch](remote-read-index-linked-lru-df7172.patch). It leaves MA1499's position layout, budget changes, and [LR510](../LR510/RESULT.md)'s sampled fences separate.
