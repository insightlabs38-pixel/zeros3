# 1206 — compressed cluster versus existing unchanged-block suppression

Healthy local reference, actual previous SQLite sparse/dense and ext4/SquashFS raw source media files verified whole SHA. Deterministic projection of up to32 distinct nonzero 64KiB cluster samples per source, five explicitly controlled base mutation densities (1/2/4/8/16 changed native4KiB blocks per cluster). Current native imgState.write with raw actual base/target states performs its own unchanged-block suppression into a private exact receiver oracle. Compare actual full pre-encoded healthy Go DEFLATE frames with changed-span compression (same codec), including hypothetical64B per frame. Native inflatePrefix must reconstruct complete exact projected raw target in both encoded paths. Distinguish modeled transfer bytes from network; no actual QEMU packed host descriptors, no protocol change or source-integrity weakening, native current raw writer remains the baseline. Primary QEMU and source-boundary note included.


Exact original historical artifact sha256: d167c7457eaa06aa93bccf33a3dd883789380032fea1b36838055de6d71bb20d. Independent study or checkpoint; not a cumulative patch.
