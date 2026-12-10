# Exact windowed-delta audit handoff

Baseline: integrated DF65/66 097a411a83bf7e7a323ddc16d3c9f05e929b0b40. Use [the combined patch and qualification](MA1052/RESULT.md) for the whole set, or select independent pieces below. Audit publication only. Nothing was merged into production.

- [MA1035 estimator/refiner](MA1035/RESULT.md): exact stats, no unnecessary compression or copy when a ranking already has literal bytes, and reusable match scratch. Exact dry/apply plan hashes.
- [MA1038 ordered anchor staging](MA1038/RESULT.md): same sampled anchors, order and table; bounded per-lane staging. 96 MiB Git TAR sampled incremental heap 67.7→22.9 MB; fixed slot array unchanged.
- [MA1050 verified uniform fast lane](MA1050/RESULT.md) includes MA1038 in its combined patch; optional narrow addition for zero or uniform bases. It first verifies every byte, not a probabilistic format change.
- [MA1046 window table sizing](MA1046/RESULT.md): same metadata bytes, no stride index. 4,096-row isolated open allocation 1.18→0.46 MB.
- [MA1045](MA1045/RESULT.md) is the important negative: 256 KiB scan chunks reduced direct-file allocation but raised actual pack ReadAt returned bytes 10–19%. Keep existing 1 MiB. [LR401](LR401/RESULT.md) held speculative pre-touch.
- [LR402](LR402/RESULT.md) found meaningful logical page churn on real release pairs, but allocation and physical packed-read behavior need native attribution. No default scheduling change.
