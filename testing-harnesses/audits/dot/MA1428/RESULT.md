# MA1428: pruning watermark matches the fresh reference on real rewrites

Test-only DF71/72 candidate. A successful history-prune frame that removes rows records its committed journal sequence. A partial raw-pack sample from an earlier mark is refreshed; the cache stores the sequence of the mark it actually sampled. The existing fully-live reuse path is unchanged. This only addresses committed history pruning, not all possible causes of liveness changes.

Across 24 real paired fixture shapes (72 actual stores across incumbent, forced-fresh, and candidate arms), the watermark matched every forced-fresh probe and rewrite decision. The incumbent differed in eight shapes. Three additional past-mark controls computed a sample after a newer prune but using an older mark; each kept the older stamp and refreshed again at the next genuine mark. Exact retained bytes and deep reopen verification passed in every arm.

This is an experimental invalidation candidate, not a production patch. A global prune watermark can conservatively invalidate unrelated partial packs; MA1427 shows why repeatedly clearing them in fixed order needs a separate fairness check. No pack-format, verification, or deployment default changes were selected.
