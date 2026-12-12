# MA2065: count actual dictionary assembly shapes
Pinned DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Inspect
actual chosen frame dictionary descriptors after native encoding and
byte-exact replay on curl, nginx and zstd public release members.

Among 58 primed broad-dictionary frames, 19 used several ranges. Growing an
assembly buffer consumed 106 capacity growth events and 2,660,096 cumulative
capacity bytes vs 58 exact-size buffers and 1,813,429 requested bytes.
The one-window lane had only single-range buffers, so there is little or
no gain expected there. This is capacity accounting, not total allocator,
store latency, or physical I/O. MA2067 tests the isolated exact read-side
change with the real reader and normal signed lifecycle.
