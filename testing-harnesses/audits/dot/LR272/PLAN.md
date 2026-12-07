# LR272: verify cold readahead on the descriptor the engine actually reuses

Use the unchanged measurement-only pack-open observer from LR270 and record its successful scoped fadvise against the native file object. Under the existing serving cache mutex, before time starts, inventory active local pack descriptors and require they were marked with that policy. Ensure no new cache opens during comparison and do not force descriptor closes. Continue qualifying real OS cold cache through mincore and exact pack demand. Engine bytes, wire and configuration defaults unchanged.

Run the same two mirrored processes per arm, 12 comparisons per shape, groups of adjacent/span-spaced requests at 4/64 KiB. Require actual verified cached descriptors, ≥10 of 12 matched cold pairs per lane, and ≥25% fewer process-read bytes without >5% slower wall in two real 64 KiB workloads to warrant a future policy. Report all low-span and adjacent tradeoffs. No production setting change.
