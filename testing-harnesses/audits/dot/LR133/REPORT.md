# LR133 complete: physical disk-cache footprint is not logical slot bytes

**Native accounting:** Set the exact budget to 2,048 × (16 KiB+8).
Dense placement charged and used **33,570,816 B**. Non-adjacent placement
(strides 2, 16, 32) charged the same but used **41,975,808 B** on ext4.
Reopen measured the physical value correctly. In a separate 512-slot
probe, invalidating by zeroing trailers dropped the in-process charge
from **8,392,704 B to zero**, while the file still used **10,493,952 B**.
Refilling different slots used **20,987,904 B** at the same 8,392,704 B
reported charge. Old reads missed, and new pages read byte-exactly.

**Format exploration:** 300 timed cells across three page widths, four
localities, independent seeds, warm and fadvise-cold data. Keep payload,
page index and per-slot CRC32C checks. At 16 KiB, random 2,048-slot
placement allocated **1.24× payload** interleaved, **1.02×** with a split
logical trailer plane, and **1.11×** with one trailer block per 64-page
stripe. Strided 4 KiB slots were 2.00×/1.07×/1.50×. Dense and stripe-local
placement had little space to recover. These are filesystem blocks
allocated to files, not SSD controller write amplification or true
production device wear.

Split trailers can reject holes before reading payload. Warm results
often improved, but fadvise-cold 16 KiB stripe-local reads regressed
**292.8→496.3 ms** and **174.4→281.1 ms** on independent seeds; cold
strided reads improved. File organization and request locality change the
answer, and a split format needs its own crash/restart compatibility work.
All payloads and cache misses were checked. The cold test drops Linux page
cache by advice, not the storage server's or device's internal cache.

**Decision:** no cache format change. Advance the narrow accounting fix
first: reserve writes against physical allocation and do not credit actual
bytes back when only an integrity trailer was zeroed. Preserve the aligned
layout controls for later use.
