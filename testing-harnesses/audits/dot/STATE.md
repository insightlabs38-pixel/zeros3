# ZeroS3 Dot research state

- LR38 ACTIVE, owner eaa370677ffa48494ad8aaa68fec7171, lease through 2026-12-05T13:15:19Z.
- 20 native traces across 5 family/discovery lanes and real serial/parallel execution; the serial LRU model reproduces every hit and eviction. Per-policy weighting did not beat LRU on the first trace of any lane at 48 MiB. The current fixed-order fractional oracle leaves only about 5–9% headroom for weighted recomputation on those traces.
- All six text verification windows did the same 864 builds. Retain the default pending further evidence. New lane: two exact six-byte slot layouts preserve the full 24-bit tag and a safely bounded 24-bit offset, then measure actual retention/CPU/peak RSS. See LR38/SOURCES.md.
