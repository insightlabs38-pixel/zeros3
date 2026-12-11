# LR435: little sustained feedback change, but a cost signal on the larger live cache

12,288 exact signed authority ranges, no fallback and deep Verify. Held the cache live through four alternating scan/recurring phases; 2 and 4 MiB caps, four counterbalanced pairs per cap. The only diagnostic change is DF70's owner-only miss counting. Ordinary native measurements with warm backing packs.

- Final per-shard throttle vectors matched in all pairs. Intermediate phase vectors matched all 16 pairs at 2 MiB and 14/16 at 4 MiB. Actual admits, evictions and hits varied slightly even within the same request layout. This is not evidence of the sustained policy change from the synthetic LR434 boundary case.
- End-phase counts differed as expected: **927–945 vs 601–617** reported misses at 2 MiB, and **325–344 vs 222–238** at 4 MiB. This does not mean fewer logical data fetches or additional resident hits.
- CPU median was 0.990× at 2 MiB (0.398–1.159×), but **1.158×** at 4 MiB and all four pairs were slower (1.063–1.469×). Allocated bytes stayed near parity. Keep the independently verified counter fix, but hold any rollout recommendation pending the MA1165 one-lookup candidate and a follow-up repeat. This workload has no cache purge between requests, unlike MA1159. No deployment p95/throughput claim.
