# MA3186 · Qualified guarded snapshot key arena

The [combined engine patch](sealed-df9596-compact-snapshot-index-guard.patch)
uses one stamp on DF95/96 engine `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`.
Candidate `54d795831684bb2321d4b7fdb6d1b3232e98f1b1`.
It includes MA3181's compact UUIDs. Apply the same
[fuzz accessor companion](../ma3181/snapshot-index-fuzz-accessor.patch)
to the pinned owner test, not another engine patch. Both files passed
exact forward and inverse reapplication.

The key arena engages only on 4,096 or more rows when 8-row anchors
save at least 25% versus flat offsets, including offset bytes. The
CMake fixture matched all 29,126 native ranks/IDs and 19 signed
comparisons in each phase. Both the 64-key small case and 8,192 opaque
keys stayed on stock key strings. Twelve groups per focused and race
phase and both Linux builds passed.

The separate [MA3184](../ma3184/README.md) experiment observed 39% less
live session heap on the CMake path shape with compact UUIDs held
constant throughout. No general lookup speedup, and no persistent
encoding, digest, or session-limit change.
