# MA2278: Standalone lazy paths in ordered GC enumeration
Pinned DF82/DF83 `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`, engine blob
`649a7525f33c60466fbab33a24e5dac106814c97`; patched engine
`529fd75dcde5f593c11b90d6412cfdc3306546d9`. Apply with zero fuzz. No
changes outside maintenance candidate enumeration.

Respect the same lexical recursion and root Lstat semantics, do not
follow directory symlinks, and build leaf paths only after the original
name, liveness, Info and age checks select them. The ordered deletion
budget, mark, graph, read/write quiescence and destructive phases remain
the same. Rebalance is not modified in this standalone patch.

All 81 native ext4 lists from the active graph fixture were exact.
Quiet allocated-byte ratio was 0.754× versus both identical stock labels,
whole listing CPU 0.913×/0.930×; expired allocations 0.796× and bounded
0.957×. CPU effects on bounded enumeration were small. The broader
normal online maintenance, graph and small-packed-object checks are
reported separately; do not equate this with whole-pass speed or
reclaimed space.
