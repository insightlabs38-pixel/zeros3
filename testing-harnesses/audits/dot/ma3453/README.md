# MA3453: bounded bulk scratch on real signed transfers
Signed loopback allocation per transfer, same earlier binary descriptor
patch in both arms:

| Logical payload | Fetch stock → bounded | Upload stock → bounded |
|---|---:|---:|
| 31 B | 278→16 KB | 276→14 KB |
| 1 KiB | 292→31 KB | 281→20 KB |
| 32 KiB | 426→197 KB | 354→125 KB |
| 256 KiB/mixed maximum | unchanged within noise | unchanged within noise |

All five paired allocation directions matched for each sub-maximum
case. Timings mixed by size, no general throughput claim. Normal/race
verified actual signed bytes and idempotent uploads. The original
aggregate-bound refusal still fires before scratch slicing; failed
frames, verified prefix, and publication behavior match unchanged
tests. MA3463 gates the clean variant independently.
