# MA1197: fixed local slot frame removes write-path allocations

**Advance only to signed-read / concurrency qualification.** At the
stock 16 KiB page size the file write can format its CRC trailer in a
fixed local frame. An oversize input keeps the heap path. One pwrite
per slot, short-tail bytes, placement, CRC, eviction and disk pressure
checks are identical.

| Pages | Median allocations by bytes, stock → fixed local | Paired CPU ratio (range) |
|---:|---:|---:|
| 16 | 281,808 → 4,304 | 0.740× (0.269–1.475×) |
| 768 | 14,281,344 → 142,960 | 0.577× (0.522–0.803×) |

Seven interleaved pairs per size. All fourteen paired file fingerprints
were byte-identical, selected first/middle/short-tail reads verified after
reopen, and stock DF23 restart, eviction, torn-write and CRC recovery
passed with the alternate frame. Wide kernel CPU improved in all seven;
small timing was noisy. The 16 KiB stack cost is per active writer and
the CPU comparison is not end-to-end remotely signed latency. MA1203
measures the selected path under actual signed reads, concurrent fetches,
persisted hits and a disabled-disk control.
