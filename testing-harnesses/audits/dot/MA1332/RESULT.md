# MA1332: carry the qualified prune optimization onto integrated DF71/72

Read-only source is research/next at
7f46a23d99a45afe261c205eeb7067023cfeaf32. The 13 semantic
hunks from MA1330 applied with zero fuzz; the generated producer
source stamp was regenerated against this revision and kind keys
were unchanged. The cumulative patch in this directory is the
one to use on this base, instead of a DF69/70 patch.

Thirteen focused groups passed normally and under race: exact
durable frames, legacy name normalization and ID forms, replay,
crash boundaries, memo and shared roots, plus real DF71 compact
and mixed-generation stores and DF72 compression selection.
Linux amd64 and arm64 built. The published patch reconstructs
the exact tested engine. No protected branch was changed.

The DF69/70 four-arm experiment establishes the original measured
gains. This is a same-semantics port and qualification, not an
assertion of the same timing on DF71/72. Separate compact-store
before/after samples are in progress.
