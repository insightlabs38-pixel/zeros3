# F30 future ideas (not built, not measured)

1. Typed-root closure in the engine proper. The lab seam covers the full reachability scan only. The DF49
   incremental reference graph, verify -deep and every GC entry point need the same callback, keyed by a
   registered content type, before any typed root can live next to S3 objects.
2. Fence the typed-root bucket from the S3 surface (no PUT/DELETE/COPY of root keys from outside the
   engine), so a client cannot replace a volume root with an arbitrary object.
3. Root updates without history archiving. Every flush archives the previous root (375 history roots after
   376 flushes). A per-bucket "no automatic history" switch, with explicit snapshot roots instead, removes the
   retention coupling and the prune step.
4. Multi-root units larger than one record. A partitioned namespace commit of >512 roots does not fit one
   publication unit today; a chained unit (or a unit record that points to a list record) would keep the
   group atomic instead of splitting it.
5. Validate all members of a multi-root submission before collecting records, or carry shared records in a
   member-independent list, so a failing member cannot strand a record another member references.
6. Seal-debt-aware policy screening: charge the deferred seal (fold) cost when the log is unsealed at the end
   of the screen, e.g. by forcing one seal inside the screen or pricing it with F28 per-byte costs.
7. Real journal-record namespace variant (one small record per namespace op, periodic checkpoint into the
   B+tree root). Modeled here at about 1/20 of the per-sync metadata of a root swap; needs a checkpoint and a
   replay oracle before it is a fair contender.
8. Split publication mode: truncate a final journal frame that fails its checksum when it lies beyond the
   last synced length, instead of refusing to open (txn mode already recovers these cuts).
9. Fine-grained concurrency in the file system prototype (per-directory locks, group commit of concurrent
   syncs) and an NBD or FUSE front end, once the root primitive is in the engine.
10. Log overlay residency: keep the patch index on disk (sorted by page) so open does not load every logged
    byte; bound resident overlay memory separately from the seal threshold.
