# MA3078 · Namespace-cache shard balance

MA3073 found repeated hot points still churned at 1 MiB with scan
admission disabled. For generation 6871, DF94's current page hash maps
the first 16 consecutive pages into only four cache shards.
Test three fixed-capacity alternatives: multiplicative high bits,
full avalanche, and avalanche by 16-page group with the low nibble
permuted within each group. Hash placement is volatile only.

Reuse real DF94-written and CRC-checked pages from two release trees.
Compare ordinary contiguous spans, rotating sweeps, aligned stride
groups and both fitting and oversized reuse. Keep cache size, LRU, page
admission and validation unchanged, with stock A/A and 32 MiB control.
Select on exact logical page reads, foreground misses and worst coded
lanes; do not infer throughput or change the default without native
concurrent validation.
