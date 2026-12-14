# MA3157 — six independently qualified DF95/96 changes in one patch

Exact owner `f116e8feb7e5f94ae39034b7d017d6f2b774aee7`, combined
candidate `495b7b6a941781933bbb36a217d1fc7da429a8c0`. Use this
one-stamp patch **instead of** stacking the separate stamps for
[MA3122](../ma3122/README.md), [MA3126](../ma3126/README.md),
[MA3134](../ma3134/README.md), [MA3141](../ma3141/README.md),
[MA3145](../ma3145/README.md), and [MA3146](../ma3146/README.md).

All 22 semantic spans match the original frozen owner and do not overlap.
Only generated source maps and producer fingerprints were recomputed.
44 focused and 44 race groups passed, with 240 exact point lookups and
three restores per phase, exact signed descriptor, scrub-repair cut,
physical history graph and warm cache controls. Exact zero-fuzz
reapplication and inverse plus Linux amd64/arm64 builds passed.

This is a compatibility and correctness result, not a combined throughput
claim. It includes none of the still experimental grouping, scrub worker
scratch, lazy stage, donor caching, chunking, or prune planning policies.
