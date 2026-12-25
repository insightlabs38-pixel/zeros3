# 1206 — compressed cluster versus existing unchanged-block suppression

Healthy local reference, actual previous SQLite sparse/dense and ext4/SquashFS raw source media files verified whole SHA. Deterministic projection of up to32 distinct nonzero 64KiB cluster samples per source, five explicitly controlled base mutation densities (1/2/4/8/16 changed native4KiB blocks per cluster). Current native imgState.write with raw actual base/target states performs its own unchanged-block suppression into a private exact receiver oracle. Compare actual full pre-encoded healthy Go DEFLATE frames with changed-span compression (same codec), including hypothetical64B per frame. Native inflatePrefix must reconstruct complete exact projected raw target in both encoded paths. Distinguish modeled transfer bytes from network; no actual QEMU packed host descriptors, no protocol change or source-integrity weakening, native current raw writer remains the baseline. Primary QEMU and source-boundary note included.

Initial actual run passed exact bytes but revealed a sampling defect: stride37 shared a factor with the complete ext4 and SquashFS cluster count, resulting in duplicate chosen clusters. Initial receipt preserved and not used as a distinct-sample claim. Retry chooses a coprime stride and independently detects all repetition, with all native paths and other fixture controls unchanged.


Exact original historical artifact sha256: 767683f9ed9177a27167462dbfb857fae3ba05f607223840f34f83c078ce265e. Independent study or checkpoint; not a cumulative patch.
