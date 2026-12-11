# LR523: why metadata and remote data do not need the same admission cost

[CoCache, ICS 2026](https://doi.org/10.1145/3797905.3806075)
treats metadata and data hits as coupled rather than assuming
one fixed split. This reduced model compares a pooled
[GreedyDual-Size](https://www.usenix.org/conference/usits-97/cost-aware-www-proxy-caching-algorithms)
policy with fixed partitions and phase-aware partitions under an
8 MiB modeled budget. It is not a CoCache replication.

Six deterministic phases switch between wide parsed indexes,
small compact indexes, broad scatter and a hot payload subset.
Index and data lookups share no alias across distinct representations.
Cost weights are sensitivity parameters, not measured ZeroS3
latency. Keep hit/miss counts, not inferred wall times.

- When a data miss costs 20 units versus 3 for metadata, the best
  fixed split beats cost/size pooling by 0.6%. At 12 or 24 metadata
  units the cost/size model beats the best fixed split by ~9–12%.
- Shared LRU always promotes local parse metadata and costly
  remote data identically. In the low metadata cost case it is
  22% worse than the best tested fixed split.
- A lagging phase-based split is 10–20% worse than the best
  fixed baseline. Knowing the prior phase is not enough.

Keep current policy. Native follow-up is deliberately small:
measure actual metadata and remote payload pressure across
matched configured totals before considering a shared cap.
