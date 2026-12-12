# MA2144: Independent compaction membership holdout

Hold out zstd sources, 256 KiB groups and sixteen keys with multiple publication frequencies. Across 36 real clone/compact/reopen cycles, every arm preserves report, all unique older memberships, exact winner offsets, per-group live bytes, and all original objects. Each run compacts seven groups, copies five frames and reclaims 1,898,518 logical bytes; the holdout drops no tombs. MA2139 covers ordinary dropped tombs.

Restricting the older-membership search to winning tombs has paired median CPU 0.524× (9/9 wins) and wall 0.553× (9/9). Adjacent older-sequence coalescing alone reduces full-open allocation only 2.1%, with lower compaction CPU in 7/9 pairs. The combined arm is slower than search gating alone on this holdout. Keep the narrow gate separate from any index-layout change. CPU and wall are measured only within a deliberate supersession-heavy fixture and do not generalize to ordinary reads.
