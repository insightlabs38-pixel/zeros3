# LR263 complete: known members cannot capture most physical adjacency

3,072 exact matched readings (1,536 reference/candidate pairs) on normal packed DuckDB HAR stores. ReadAt and stored-byte counters were observed in actual native packed readers. No synthetic locality or WAN timing was assumed.

The first value/level node policy cut clustered 1 KiB ReadAts by **1.86%** at 16 columns and **1.69%** at 561, not the preregistered ≥15% target in both. The best narrow scope was 4 KiB HAR128 Zstd, down 12.79% clustered / 13.53% dispersed. Explicit direct members alone did nothing on the two plain shapes and cut at most 6.64% of calls in the Zstd shape. All 1,139 prefetched members were demanded, no individual paired count rose, and total stored bytes were essentially unchanged.

The gap with LR261 arises because many adjacent records only become known after a verified node or sequential leaf is read. This trial tests the existing prefetch operation with recipe-known identities, not a safely schedulable leaf oracle. Early read timing, warm end-to-end CPU and remote billing are not qualified. **Do not add this policy to the default reader.** Retain the exact harness if future read scheduling makes more leaf identities cheaply available.
