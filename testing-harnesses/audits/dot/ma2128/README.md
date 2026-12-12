# MA2128: exact sealed journal scratch portfolio

Pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Combines
MA2123's actual-size staging buffer and MA2127's size-class
verification schedule in a single stamped patch. The writer
still computes and verifies the same segment hashes and index.
The reader still verifies every complete file before reads proceed.
Neither the logical segment order nor any on-disk bytes change.

MA2120 measured 41% lower allocation on small writes. MA2125/26
showed the size-ordered reader avoids the rising-size growth tax
and saves allocation on mixed real opens. These are independent
scoped measurements, not a universal startup speed claim.

This is the seal-specific portfolio from pristine DF81; it does
not include the separate MA2118 reader/journal/source bundle or
prototype compaction formats. Do not stack stamped patches.

Qualified engine: `e892c6b3019d22098e96bc4434914270c2729d45`.

Seven focused and five race groups, 144 exact release-proof rows,
54 exact signed responses, fresh pinned application and both Linux
builds passed. The proof includes normal/concurrent sealing, exact
staged/reopened cursor, and size scheduling that leaves the logical
segment chain unchanged.
