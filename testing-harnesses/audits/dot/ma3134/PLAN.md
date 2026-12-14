# MA3134 · Compose checked history-root marks on DF95/96

Both MA3112 and MA3114 are sealed separately on DF94. Compose their
logic on the current DF95/96 engine, not their stamped patches.
If both rows are already available as immutable in-memory overlay
slices, use the exact shared-prefix optimization where representation
root hints cannot need it. Otherwise use the checked streaming base
row path at 4 KiB and leave the existing small-row decode.

The two cases are deliberately disjoint. Verify both against
independent full graph scans, including representation roots,
consolidation, prune, concurrent authority changes and damage
fallback, then seal only if normal/race and both builds pass.
Archive point lookup is not part of this patch.

DF95/96 source review: checkpoint restore builds a fresh row,
prune constructs a fresh retained slice, and commit append only
writes beyond the prior slice length, setting its new entry's
sequence before publication. Graph captures retain the overlay
blocks and a generation reference. This supports prefix identity
only for two direct overlay hits, not persisted-row storage identity
or guessed equality across captures.
