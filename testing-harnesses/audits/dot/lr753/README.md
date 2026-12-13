# LR753: exact encodings for proof schedule metadata

Measure three separable representations over the pinned DF87
planner's actual event sequence: run-length root ordinals, a
fresh-read counter plus sparse repeated events, and implicit
one-use counts plus exceptional reused-read counts. Reconstruct
every event, use count, and original read ordinal before quoting
any footprint. Keep the full digest/read array; the exact plan
order, cache retention budget and cryptographic proof are unchanged.

Choose each encoding only if its raw lengths are smaller than the
flat schedule. These are final array byte bounds, not peak memory:
the probe initially builds both forms; a real transfer must encode
directly/in-place, check actual heap and CPU, and avoid extra
temporary allocations. Wide-shard traces derive from real release
CDC inputs and only change identity across synthetic shards.

All 40 budget/fixture schedules matched exactly. At 64 MiB: the
disjoint compressed-input curl shards can use 164 KB instead of
636 KB (74% less final metadata); the expanded CMake shard estimate
drops 1,970→1,088 KB (45%), driven by mostly fresh ordinals and
counts. Highly shared curl aliases win nothing with the flat-vs-
sparse choices, in either scanner mode. Start by qualifying the
simpler identity ordinal/count case directly in the planner; do
not turn these model savings into a peak or runtime claim.

Dense cases have a different frontier: fixed-width ordinals
may shrink copies even when run lengths are one and sparse
replay is larger than flat. LR754 tests that separately.
