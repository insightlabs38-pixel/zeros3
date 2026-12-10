# MA1072: immutable Brotli stream probe state

Pinned integrated DF65/66 and Go 1.27. Hoisting the immutable storage-block lookup map avoids rebuilding it between speculative CMD cursor probes. The second arm precomputes per-quality block-mode alternatives without changing search order. All nine valid shape × producer-quality configurations derived identical recipes and replayed identical bytes across the four variants, twice.

The duplicate unchanged ratios span 0.15×–2.72×, invalidating apparent pilot speedups. The map-only arm saves four allocations on the mixed quality-9 case (178→174), under 0.01% in allocated bytes there. Candidate-list hoisting adds 22 allocations in that control. No default change or wall-time claim. Further speed work should target candidate materialization or the repeated encode, which dominate over rebuilding this map.
