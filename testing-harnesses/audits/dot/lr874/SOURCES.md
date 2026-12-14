# LR874 update economics

[S2's November 27, 2026 implementation report](https://s2.dev/blog/segment-packing)
groups small ready-to-tier segments, keeps large segments independent,
and addresses each member by its exact range. Packed segments with
different expiration schedules can pin the same object and require
later compaction. Its request-price win is not evidence for local
ext4 occupancy or SSD wear.

[Baron et al., FAST 2026, §3.3](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
price sealed-container compaction by rewriting retained bytes rather
than treating object deletion as immediate physical reclaim. This
motivates counting the whole replacement in the audit's shard model.

[Segcache, NSDI 2021](https://www.usenix.org/conference/nsdi21/presentation/yang-juncheng)
groups similar lifetimes so batch expiry can be cheaper than
per-object expiry. Its in-memory schedule is not a deployable plan
cache policy. If fixed shards prove expensive after version edits,
the next concrete test is to group contemporaneous cache cohorts
and measure how often their lifetimes diverge in ordinary optimize.
