# 1206 — compressed cluster versus existing unchanged-block suppression

Healthy local reference, actual previous SQLite sparse/dense and ext4/SquashFS raw source media files verified whole SHA. Deterministic projection of up to32 distinct nonzero 64KiB cluster samples per source, five explicitly controlled base mutation densities (1/2/4/8/16 changed native4KiB blocks per cluster). Current native imgState.write with raw actual base/target states performs its own unchanged-block suppression into a private exact receiver oracle. Compare actual full pre-encoded healthy Go DEFLATE frames with changed-span compression (same codec), including hypothetical64B per frame. Native inflatePrefix must reconstruct complete exact projected raw target in both encoded paths. Distinguish modeled transfer bytes from network; no actual QEMU packed host descriptors, no protocol change or source-integrity weakening, native current raw writer remains the baseline. Primary QEMU and source-boundary note included.

Initial actual run passed exact bytes but revealed a sampling defect: stride37 shared a factor with the complete ext4 and SquashFS cluster count, resulting in duplicate chosen clusters. Initial receipt preserved and not used as a distinct-sample claim. Retry chooses a coprime stride and independently detects all repetition, with all native paths and other fixture controls unchanged.


Exact original historical artifact sha256: 17cdf85911ce0f74fe9759844b7a8d7644c318fff69a13fd6a4883252ddc62ca. Independent study or checkpoint; not a cumulative patch.
