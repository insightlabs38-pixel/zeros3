# MA2870 — Price exact descriptor reservation and one uncovered destination

A dense fenced bind knows the exact number of valid covered files after
accounting. Reserve those descriptor rows once instead of repeatedly
growing the slice. In a separate arm, when bound and uncovered packs
coexist, write newly loaded descriptors directly into a combined buffer
rather than allocating both an uncovered buffer and a later copy.
Preserve pack numbering, failed-file ordering, and flags. Drop excess
combined backing capacity on high-failure controls.

Compare two isolated arms and their combination on complete native
reopens with dense, half, sparse, and unbound inventory. Exact signed
reads, complete pack bytes and deep verify remain required. A bounded
reserve is a transient allocation improvement, not physical storage.
