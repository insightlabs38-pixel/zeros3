# MA2054: fuse the two shift-coded programs
Baseline `4074ce8cc838b1dfee37962979978d1adcefa1ea`, Go 1.27 linux/amd64.
Uses MA2051's release matrix, LR651 helpers and LR631 archives. Encoding modes: stock,
fused, fused with capacity hint. Both fused modes assemble the inline and literal-first
programs in one traversal and reuse the same encoded copy header. All 81 envelope and
ordered-layout configurations matched, as did direct comparisons across literal/offset boundaries.

Fused + reserve median allocation ratios were 0.929 frame-only, 0.908 planner, and
0.885 no-demote; wall ratios 0.971, 1.027, 0.976. Planner time did not improve
reliably. This is a test-only alternative, not a promoted patch.
