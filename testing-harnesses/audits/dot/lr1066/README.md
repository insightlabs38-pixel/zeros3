# LR1066: clustered lookup savings can charge expensive late writes
Follow-up to the [SpurDB query shapes in LR1064](../lr1064/README.md). Actual
new encoded Parquet bytes, not a model of engine dedup or a provider invoice.
Each arm retained all 14,064 exact rows in DuckDB 2.0.1, with 64 new late spans.
- One touched prefix: immutable base+tail adds 8,725 B; fixed-prefix rewrite
  writes one ~373 KB file; global rank recluster writes ~1.36 MB across all four.
- Same late count spread across four buckets: base+tail adds 8,736 B, fixed
  prefix rewrites all four (~1.35 MB), rank recluster ~1.36 MB. Result is
  conditional on touched shards, not just late record count.
- Final snapshot sizes remain close. Append-tail adds a fifth file and may
  grow reader seek overhead over repeated arrivals; that is distinct from
  byte cost of the current write. MA4450 tests actual native storage and
  signed Parquet bytes for these layouts; don't call complete-file byte
  differences physical ZeroS3 retention.
