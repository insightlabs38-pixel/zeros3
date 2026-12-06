# LR113: verify snapshot catalog entries without retaining every row

Compare identical catalog scans producing full descriptors or immediate
summaries on flat, paged and mixed immutable snapshots. Measure total
allocation and retained live memory independently. The existing page,
digest, descriptor and sorted first-error behavior remains authoritative.
Separate repeated page/serialization work from response retention.
No destructive-GC changes in this batch.
