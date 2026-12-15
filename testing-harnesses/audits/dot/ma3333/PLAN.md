# MA3333: Qualify the broad streaming prune plan without lab switches

Both real checkpoint/overlay sizes found bounded allocation and
ordering evidence. Preserve the incumbent single-key path and
exact prefix namespace ordering. Do not skip a deleted bucket:
its prior histories still exist. Capture the same immutable view,
discard provisional state on errors, and release the pin before
the final ordered output is filled.

Qualify archive eligibility, deleted buckets, snapshots, actual
checkpoint cuts, reopened exact roots, producer and both builds.
No journal, checkpoint-format, expiry rule or storage-layout
change. Keep separate from standalone frame-writer stamps.
