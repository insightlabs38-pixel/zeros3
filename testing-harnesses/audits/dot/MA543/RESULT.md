# MA543: hard replay has a 1 KiB isolation opportunity, not a broad one

Default profile refused structured construction of all four candidate hard fixtures. Preserve that control. The existing planner opt-in admitted two actual Brotli and one LZ4_RAW fixture, still refused Brotli q11; ordinary Snappy/Zstd were exact with zero hard jobs. **1,280 exact served ranges** across admitted files and control codecs, 64 spread ranges at each 1/4/8/64 KiB (plus 512 independent ordinary control ranges from the default attempt).

- At **4 KiB**, only 17/176 and 19/173 hard jobs (Brotli), or 23/146 (LZ4) are isolated; at 64 KiB none. The original general 4 KiB gate failed.
- At **1 KiB**, 42/80 and 41/80 Brotli jobs and 49/80 LZ4 jobs are alone before their ordered queue barrier. Uncompressed data presented to those jobs is an estimated 6.4/6.3/8.6 KiB averaged across 64 sampled requests. This is materialized-input geometry, not yet saved heap bytes or CPU.

[MA548](../MA548/PLAN.md) tests precisely the narrower positive 1 KiB geometry. No default codec setting, no blanket serial replay and no change to token limits.
