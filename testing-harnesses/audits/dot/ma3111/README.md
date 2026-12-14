# MA3111 · History-page compression on actual release stores

Native checkpoints cover six official curl releases and two adjacent
CMake releases; all 15 exact shadow layouts and 1,920 sampled point
decodes passed. The shadow containers include framing and offsets.

Single-page DEFLATE-6 released 12 KiB from 84 KiB of allocated shadow
history blocks for incremental curl (808 archived entries); it
released 76 KiB from 316 KiB in the deliberately republished control.
Point expansion stayed equal to the original decoded page size.
Four- and eight-page groups were dominated on these measured storage
and point-work axes, expanding up to 6.1× as much per point.

The adjacent CMake pair retained only one sampled entry, so its zero
savings are a shallow negative control, not a representative holdout.
MA3120 tests earlier CMake history with C++ paths included. No default
change and no whole-store or device latency claim.
