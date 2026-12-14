# MA3012 · Keep sparse delta allocation gain without changing dense path

Use the existing edit count: omit the discarded shared list
only at or below one eighth of target refs. Dense and import
still take the existing path; all digests and exact shared
comparisons are unchanged. All six threshold cases passed.

Sparse and unchanged exports each saved ~1.75 MB in all six
pairs (0.960 and 0.923× allocation). Dense allocation
was unchanged, and dense CPU tracked A/A (0.974× vs 0.971×).
Sparse and unchanged timing was not a robust broad win.
All 54 output hashes and reports plus full/packed/delta
restore checks matched. This supports a scoped allocation
patch, not an unconditional CPU optimization.
