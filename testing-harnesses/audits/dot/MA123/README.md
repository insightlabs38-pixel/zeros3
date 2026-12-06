# MA123 complete: bound pack-window residency and share duplicate reads

**EFFECTIVE for the existing sparse-window option.** Enforce a real 1 MiB retained-capacity limit, compact and clear evicted pointers, and reuse one in-flight read for compatible slices. Keep an inline solitary reservation and allocate the result channel only when a second reader actually joins. The current 128 KiB alignment and default-off option, read integrity and wire formats are unchanged.

| Controlled check | Stock → selected |
| --- | --- |
| Extended-window retained backing capacity | 3,136,360 B across 8 windows → 784,090 B across 2 |
| 32 overlapping readers in one cache | 32 reads / 4,194,304 B → 1 read / 131,072 B |
| Smaller follower behind a compatible wider read | 2 reads / 311,584 B → 1 / 180,512 B |
| 12 repeated wide requests | 3 reads and 913,280 B in both; wide reuse is retained |
| Signed authority ranges | All 72 byte-exact; 106 window reads per 36-request configuration in both builds. Measured bytes differed by about 1%, so no signed throughput or byte saving claimed. |

Compatible pending work has the same pack path, covers the requested extent, and spans no more than twice the follower's planned window. In-flight entries are capped at eight. A failed or insufficient leader is not an authoritative answer: the follower retries its own original read geometry. EOF and separately named paths were tested. The sharing results use one request-owned cache, not reuse across independent signed requests.

The immediate-channel alternative added three allocations to a cold miss. Lazy sharing restored the baseline's seven with about 80 additional B/op. Optional large-window bypass reduced aligned overfetch on one-off requests but prevents large cache hits, so it remains experimental. Fixed/covered/limited flights and residency-only candidates are retained separately.

In interleaved physical pack runs after builds finished, median window reads fell from 15 to 9 on blocked DEFLATE and 32 to 24 on native packs. The stage timings mix OS page-cache and allocator effects; we do not claim a service latency improvement. [Matched physical data](raw/final-quiet.tsv).

Verification includes 330 general slice cases, concurrent geometry/path/EOF controls, 252 authenticated spans on actual blocked-DEFLATE and native packs per final run, the signed panel with prefetch off/on, scoped race, six focused engine tests, vet and a standalone one-file build. [Reproduce](REPRODUCE.md); [follow-up](FUTURE.md).
