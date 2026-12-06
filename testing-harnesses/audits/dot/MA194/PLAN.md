# MA194: Native segment budgets after exact deduplication
The batch previously resized from all submitted records before checking
which physical content was already durable. Compare lazy allocation alone,
exact admitted-byte allocation, and exact allocation plus rotation.
Keep lookup order, first new-row order, exact SHA equality, fsync and
publication. Check all-known/one-new/mixed/novel/hard-limit lanes on
scratch, and separate the small target's file-rotation result from
allocation under the normal 32 MiB target. Race-test native lifecycle.
