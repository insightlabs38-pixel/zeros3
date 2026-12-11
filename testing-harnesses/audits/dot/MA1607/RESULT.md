# MA1607: direct write to the caller's CDC buffer, beyond MA1605

Both arms use the same qualified private workspace. The shadow
can place a whole verified chunk directly in the caller's current
buffer when it fits, and otherwise uses the incumbent private
workspace. All 109 source reads and object hashes remain, with
20 exact signed cross-part range responses. Direct placement
applied to 91 source chunks in each tested layout.

| Source | Median allocated bytes | Median process CPU |
|---|---:|---:|
| Loose | 713,216 -> 515,528 | 32.34 -> 32.63 ms |
| Packed | 819,528 -> 614,560 | 41.76 -> 41.95 ms |

This saves about another 200 KiB per 12 MiB assembly, not another
25% of the original's allocation cost. CPU is effectively
unchanged at the median, with timing outliers. Hold the added
cross-layer buffer ownership; use the simpler MA1605 patch.
