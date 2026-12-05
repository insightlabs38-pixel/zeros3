# ZeroS3 Dot research state

- MA55 ACTIVE, owner `e9efc51668db6ae72d410b120940e050`, lease through 2026-12-05T11:16:25Z; closed DF39.
- The absent 128-run source profile implicated repeated ReaderAt raw buffers. Exact private query scratch fell 197376 to 1792 B/op and 137.87 to 86.56 us on absence; hot overlap fell 54736 to 2048 B/op and 71.13 to 28.05 us. No cross-query caching and same native results.
- Selected composition for final check: tombstone stream, batched catalog reuse/verification, bounded merge and private per-query scratch. Retired-pointer regression excluded. Next paired selected recheck, focused lifecycle/CRC-free SHA verification, race and standalone build.
