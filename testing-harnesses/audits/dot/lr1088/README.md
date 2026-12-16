# LR1088: relocation, not just changed bytes, can dominate newer columnar releases
Use the pinned LR1086 inputs and look up each exact base-file probe anywhere in its next release. Count the union of matching target windows (not duplicate matches twice). This checks 1, 4 and 16 KiB grids sampled in the base; it is not a CDC implementation, delta codec or physical-byte promise.

Vortex append looked nearly unrelated at fixed offsets: 12.3 KB of 4 KiB grid matches. Allowing relocation found 1.008 MB of exactly equal nonduplicated target spans at 4 KiB and 1.372 MB at 1 KiB; no 16 KiB windows match. One-column Parquet edit, conversely, yielded 3.494 MB at 4 KiB instead of 442 KB at one offset. Scattered Parquet edits preserved 2.621 MB relocated at 4 KiB; Vortex's 1.130 MB match remained at existing offsets. These bounds are generated data only.

Consequently, keep frozen CDC v1 intact. If actual retention shows a missed opportunity, compare verified column-segment-aligned components or bounded matched copy recipes, with exact original-file reconstruction and accounting for tiny-member overhead. Do not report fixed-byte shifts as eliminated entropy.
