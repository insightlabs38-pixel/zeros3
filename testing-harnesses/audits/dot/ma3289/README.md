# MA3289: Sampled allocations point at per-proof piece memo state

Profile the same exact stock and flat-patch binaries from
[MA3279](../ma3279/README.md), with its genuine 4,096 pins
and migrated holdout. Both profile runs verified all bodies.
Filter stacks to the deep-body verification phase; do not use
profiled wall clock as performance evidence.

In stock the sampled phase attributed about 3.99 MB/20.7k
objects to `keepPiece`, 3.12 MB to the authority resolver and
2.36 MB to its context construction. The clean flat variant
still attributes about 3.99 MB to `keepPiece`. Allocator samples
are not RSS or a byte-accurate per-function census. They say
the next narrow experiment belongs in small real-proof context
work, not in further tuning of graph ordering.

The tracked summary strips source paths. The runner reproduces
the sampled profile; `profile-summary.py` reads the compressed
protobuf without requiring a profiler server. [MA3291](../ma3291/PLAN.md)
tests removing memo work only when exactly one verified piece
is the entire freshly resolved pin body. Keep full SHA checking.
