# LR754: test fixed-width proof IDs where run-length encoding failed

Dense history aliases defeated LR753's run-length and sparse event
choices. Use a separate fixed-width candidate chosen from the exact
maximum value for member ID, read ordinal and use count; verify every
value round-trips before pricing the shape. Keep the digest/read table
unchanged and also price independently choosing the better sparse
shape. No packing beyond simple 1/2/4-byte widths, new format, peak
RSS or runtime claim. Use the same pinned source and release-derived
controls so dense and disjoint results are comparable.

All 40 budget/fixture schedules round-tripped. The fully shared
curl alias traces that gained nothing from RLE/sparse in LR753
went 242,240→93,176 B on expanded tar and 82,800→31,878 B on
compressed inputs using 1-byte members, 2-byte read ordinals,
and 1-byte use counts. On the expanded CMake shard fixture,
independently choosing skinny or sparse columns estimated
1,969,920→708,864 B. These are final logical array lengths;
native peak qualification must write narrow columns directly,
avoid transforming full-width arrays, and preserve race behavior.
