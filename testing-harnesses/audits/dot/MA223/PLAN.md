# MA223: Bulk copy the unchanged runs in a verified descriptor merge

Scalar row comparisons and appends in applySnapshotDelta can redo work
on very sparse edits. Compare scalar baseline, binary sweep and a
short-scan/adaptive seek. Keep immutable base ownership, exact row
count and stable order, and byte-identical encoded descriptor digest.
Never skip the original per-edit no-op and existence rules.

The first allocation-inclusive sort-only pilot had a large difference
in no-edit controls even though identical operations execute. Exclude
its speed values. A corrected controlled proof reuses destination
capacity, runs 16 loops per round, rotates four arms including an
identical stock clone, and checks the original input remained intact.
On the exact native parser/serializer compare guarded and scalar
candidate on sparse, dense, regularly spaced, tail and burst edits
for 8,192 and 65,536 rows. Only promote a measured native benefit.
