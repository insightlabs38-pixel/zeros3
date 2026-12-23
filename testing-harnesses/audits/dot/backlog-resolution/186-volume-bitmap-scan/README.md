# 186: Wide sparse radix-map bitmap word iterator

Independent DF143 engine. Unit175 removed overlay suffix scanning; the actual radix tree still loops over each bit to enumerate rows and find the next allocated position. Prototype an exact word iterator for data and zero bitmaps, skipping all-zero words and visiting set bits in increasing order, keeping data rank separate from zero rows. TreeNext uses a running rank rather than recomputing rank on each chosen child. No map encoding, read or reachability changes.

Native fixture creates a fully folded 2048-extent tree with actual CLDR/CRD data and allocated zeros, fanouts 16/64/256/1024, dense 4KiB, clustered16KiB and sparse128MiB stride, exact independent extents model. Each arm reopens and enumerates 16 times, checks every expected block and sampled holes, native deep verify. 48 interleaved stock/candidate cases + 12 stock setup; exact all. Independent randomized bitmap equivalence across seven native fanouts and 2048 intervals each passes, plus compiled producer identity and exact experimental replay.

Selected median wall (16 native extent enumerations):

| Fanout | Stride | Stock | Broad word iterator |
|---:|---:|---:|---:|
|16|4KiB|0.968ms|1.348ms|
|16|128MiB|41.91ms|64.18ms|
|64|4KiB|0.434ms|0.730ms|
|64|16KiB|1.853ms|2.135ms|
|64|128MiB|36.02ms|65.36ms|
|256|128MiB|59.01ms|30.55ms|
|1024|4KiB|0.414ms|0.579ms|
|1024|16KiB|1.367ms|1.814ms|
|1024|128MiB|112.01ms|25.13ms|

Wide sparse gains 1.93–4.46x but direct broad use regresses common narrow fanout and dense/clustered cases. Host timing variation (especially 256 dense/clustered) prevents strong magnitude claims there, but narrow/default regression is consistent enough to reject broad change. Allocation remains nearly identical. Hold broad iterator; qualify a separate sparse high-fan treeNext-only implementation with original small/dense treeRows path retained. Keep all original bitmap/parser and root lifetime checks. No accepted native patch, no cumulative.
