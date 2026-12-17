# MA4872: isolate the backing array, not the transport noise

The audited serializer and its exact type declarations were extracted
from pinned generated source. A synchronous digest sink and warmed
encoder measure per-call allocation without a network/body-retention
harness. Bodies were byte-identical normal/race. A bounded no-GC window
isolates allocator behavior rather than throughput.

| Ordinary chunk refs | Body bytes | Stock bytes/call | Borrow bytes/call | Difference |
|---|---:|---:|---:|---:|
| 0 | 167 | 736 | 800 | 64 more |
| 1 | 255 | 840 | 880 | 40 more |
| 3,073 | 281,775 | 369,200 | 287,344 | 81,856 less |
| 8,193 | 752,815 | 959,024 | 754,288 | 204,736 less |

At the wide shapes ordinary allocation calls fell by one (7→6).
The nominal removed slice is 24 bytes/ref before rounding. This
justifies attributing the tens/low hundreds of kB, not MA4864's noisy
megabyte-scale transport variation. Race allocation is itself noisy:
Go 1.27's race sync.Pool deliberately drops some pooled objects, and
encoding/json caches scratch in that pool. At 8,193 the race candidate
median was ~53 kB higher; no stable race allocation/latency win is
claimed. Keep the fast overlay experimental (short replies lose) and
prioritize the stronger separate compact writer if it passes.
