# MA3870: shadow victim selection on actual ZeroS3 pack geometry
Separate the reclaim-victim choice from inferred lifetime grouping.
Ordinary puts, per-cohort compaction, deletes and prune create real live
and dead records with varied pack sizes and retire a dead pack at zero
rewrite cost. Record exact native usage and compare the current bounded
source-byte selector with an exhaustive small-candidate oracle, bound
a replacement scratch cap separately and run the stock maintenance
once. Neither the oracle nor a fallback selector is installed in the
engine. Preserve signed-target measurement for any later clean patch;
this is a local exact data replay and shadow selection only.
