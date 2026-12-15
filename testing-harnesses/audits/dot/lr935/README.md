# LR935: verified page pruning depends on grouping and churn

[Functional Decomposition of Storage Formats](https://vldb.org/cidrdb/papers/2025/p19-prammer.pdf)
(CIDR 2025) separates skipping metadata from storage layout.
[ByteHouse](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/bytehouse-sigmod26.pdf)
(SIGMOD Companion 2026) reports min/max in its descriptor
layer. [LIT+](https://doi.org/10.1007/s00778-026-00968-6)
(VLDB Journal 2026, §7) uses interval partition boundaries
to manage historical index data. None proves a gain in
ZeroS3's ordered, overlaid archive checkpoint.

The portable model checks keys, examined versions and exact
selected counts in 60 cases. It skips only full pages with
a retained verified witness for the same page and no
overlay. These simulated page rows aren't a format proposal.
At 128 keys/page, clustered histories skipped 59/64 pages
without overlays, but only 16 with 82 overlaid keys. At the
same simulated churn, 32-key pages skipped 176 pages and
decoded 38,976/129,088 rows vs 96,320 with 128 and 129,088
with 512. The assumed extra witness budget is 10,240, 2,560
and 640 bytes respectively, not a measured engine heap cost.
Scattered deadlines, one early outlier per group, and a
clock-step confined to the kept tail got no skips with the
simple summary. A cold witness got no speculative skips.

Hold any new format or global summary. A follow-up must
measure repeat dry runs on real, checked generation pages
and current overlays, keep both counts and exact time
ordering, and invalidate on page eviction/replacement.
MA3688 has native evidence for no-cutoff sizing instead.
