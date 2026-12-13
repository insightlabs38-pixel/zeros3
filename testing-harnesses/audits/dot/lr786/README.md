# LR786: what a deployable snapshot page-pack trial must prove

MA2675 validated steady-state reopen and reads; it did not validate a
format upgrade or crash recovery. LR784 and the ext4 holdout show why
an append-only sealed-page design alone is not the feature to build.

The minimum prototype should keep portable ZMP page digests unchanged
and add a new, explicitly fenced physical locator only. Do not use a
mirror as a substitute for fresh integrity checks of the authoritative
page. At every successful lookup, verify the selected page's SHA and
existing row/child structure at its bounded length.

1. Seal and sync the new pack before publishing an index generation.
   Sync the pack directory before any durable reference names that pack.
2. Publish an index generation atomically. Publish the snapshot root only
   after all its pages have durable locators. Recovery may discard orphans,
   but must never treat a missing required page as a missing snapshot.
3. During compaction, verify each live record before repacking, keep old
   index readers safe until they finish, then remove only unreachable old
   packs. The store's existing offline-GC exclusion is a safer first trial
   than trying to extend the same-process client lease across processes.
4. Start with 128 KiB packs and test retention 1/3/12, scattered and
   clustered changes, and bounded rewrite debt. Compare allocated blocks,
   syncs, read spans, and peak space including both generations.

Inject process exit after every publication boundary and reopen without a
warm memo; distinguish process-exit evidence from simulated power-loss.
Add a legacy opener that must fail cleanly on a new layout, and explicit
reversion to loose pages with byte-identical portable descriptors. Until
those tests and mixed workload latency are green, keep this experimental.
