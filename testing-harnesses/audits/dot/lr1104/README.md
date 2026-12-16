# LR1104: public real-data holdout moves the sub-leaf sweet spot
Use actual plain Vortex segment extents from the 617-field UCI ISOLET holdout files in LR1102. Preserve file order and padding exactly. This is an exact body-identity simulation with a small concat-wire estimate and known raw pack record header, not a filesystem, compressed pack or latency result.

For retained append versions, estimated raw bytes are 12.268 MB at whole segments, 10.437 MB at 1 KiB, 10.443 MB at 2 KiB, and 10.977 MB at 4 KiB. The 2 KiB choice is essentially tied on append history while costing 234 KB less than 1 KiB for the current-only case. On scattered edits, 1 KiB leads; 4 KiB is actually worse than whole segments in this holdout. A one-field edit still favors whole segments. The earlier synthetic Vortex history favored 4 KiB for append and showed a larger reduction; do not ship a width tuned to one dataset.

Use real compressed native pack measurements next. Body identity is exact, but overall estimates omit pack indexes and fs allocation; mixed versions require measuring footprint with the original versions under the same component policy.
