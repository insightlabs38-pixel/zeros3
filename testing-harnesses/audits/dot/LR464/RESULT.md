# LR464: survivor regrouping did not cut later carry on these histories

Native checkpoints on pinned DF69/70 re-established SHA-256 pack
extents and liveness for 1,233 curl, 440 nginx and 110 jq chunks.
The fixture used actual V2 68-byte record/index overhead. An
initial harness using the older V1 overhead was rejected before
any trace result was recorded and corrected.

The subsequent replay is a model, not a second native compaction
run. It charges output records, index/header bytes, block rounding,
and old-plus-new coexistence. It compares native-order carry with
age, previous-move and current snapshot-pin labels that cannot see
future death. It also reports a separate four-stream hindsight
heuristic, not an optimal upper bound. The toy geometry and
online no-lookahead checks passed.

Across 24 cells (three families, two pack targets, two pack caps,
one vs. two passes per cutoff), all three online policies matched
stock bytes of carry, final footprint, and peak in all 72
comparisons. The hindsight arm was also unchanged except one
curl cell, where an extra small pack cost 4 KiB. No nginx pack
was chosen; jq first rewrote only at the final cutoff. Curl did
rewrite before expiry, but these hints didn't improve its later
rewrite outcome. This rules out a gain on these short traces,
not on a longer or differently pinned workload. Do not change
the default or add metadata to track moves for this result.

To reassemble the audit: concatenate raw/parts/family.* to
raw/trace/family.tsv for each family; concatenate replay.* to
raw/replay.ndjson. Run node selftest.js, then node replay.js and
node summarize.js using the included native raw/focused.log.
