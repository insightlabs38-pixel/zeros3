# Ideas beyond DF182
- **Listing what changed between two snapshots.** Two catalogs differ only below nodes that differ, so a command could list the changed keys of a bucket of millions in milliseconds: an incremental backup's or an indexer's work list.
- **One row, one tier.** A leaf has no bucket, so graphs that follow tiers count by snapshot. With the bucket in the root's key range, or tiers per node, they could share leaves too.
- **The namespace checkpoint as catalogs.** The derived checkpoint holds the same rows again. If a scope's rows were its last catalog and a short log, an open would read roots; the checkpoint is derived today, and this would make nodes part of an open.
