# LR510: sampled fences as an optional companion to compact offsets

[The SEA 2025 static-index study, §4.1](https://drops.dagstuhl.de/storage/00lipics/lipics-vol338-sea2025/html/LIPIcs.SEA.2025.5/LIPIcs.SEA.2025.5.html) motivates separating sparse routing from the original metadata. Their sampled SIMD tree is not implemented here. Compare plain binary search over the original 16-byte wire headers against fixed-stride fences (16, 64 or 256); after routing, the exact key is still checked in wire bytes. Stock 40-byte decoded rows are a separate reference. The model uses nonuniform physical key gaps and verifies every returned rank, with 20% deliberate misses.

Three row counts, three live-index counts, uniform/hot/burst reads, two fully associative modeled cache-line budgets. This measures modeled line misses, **not** cycles, bandwidth, CPU cache behavior or remote request time. A compact lookup includes its extra offset-line access on hits; the hardware prefetcher and cache sharing are not modeled.

At 65,536 rows across 64 live indexes and 512 modeled lines, stride 64 reduced uniform wire line misses 13.89→10.80 per lookup and hot/scan 10.29→7.18, costing 8 KiB per index. Dense bursts already had 0.60 misses per lookup and barely improved. At 4,096 rows/16 indexes the stride-16 model won (7.65→4.73), better than stride 64 in that specific cell. At 512 rows/two live indexes, wire alone matched the best stride on misses with fewer probes. This supports measuring sparse fences only on large and mixed indexes; no fixed stride or new format is selected.

Run `node model.js`. Compare the native offset projection's measured lookup cost before adding a fence tier; the modeled winner can lose when its extra control flow replaces cached probes.
