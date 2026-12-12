# MA1959: Combine exact DF79 similarity metadata and query scratch

A single patch joins MA1932's qualified metadata paths and
MA1945's private per-target query scratch. It excludes the
separate sketch patch, new directory representations and
alternate posting merges. The original producer sums remain
unchanged. This supersedes stacking those two independent
patches, not either one's isolated benchmark measurements.

Fifteen targeted tests and fourteen race tests passed, including
rollback/publication boundaries, exact persisted catalogs and
postings, resident directory counts, parallel query ownership,
scoped discovery and applying a plan with the prior generation.
Linux amd64/arm64 builds passed; arm64 was cross-compiled.
Zero-fuzz reconstruction and hashes are in the receipt.
