# LR756: inline small source-holder neighborhoods

[ACGraph's short-neighborhood design](https://arxiv.org/abs/2511.07886)
suggests keeping tiny rows in the index instead of separately
addressing each one. The existing native window caps at 1,000
files, so three 10-bit ordinals fit with two length bits. For
longer rows, use a tagged offset to a count-prefixed uint16 array.
Measure on LR755's real per-file CDC layout, retaining the same
order and exact match checks; reproduce every holder list,
including uncommon long ones. No new persisted format.

All 36 lanes matched exact holder lists. At width 1,000, the
inline form used 202,936 versus 297,244 CSR bytes summed over
adjacent CMake windows and 128,768 versus 215,028 B in paired
CMake. Adjacent curl used 36,856 versus 55,336 B, with no spill
rows there. This excludes map keys, plan structures, and temporary
construction allocations. Targeted seek/transfer timings and real
heap measurements must decide whether narrower storage is worth
the representation complexity.
