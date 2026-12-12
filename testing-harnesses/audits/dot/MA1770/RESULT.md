# MA1770: borrow only wide loose binary manifest rows in stats

DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Apply the adjacent engine patch using `patch --fuzz=0 -p1`.

The short stats pass can consume already-validated ZMF2/ZMF4 rows directly from an owned loose-file buffer when a manifest has at least 64 rows. Small, JSON, and inline manifests keep their existing layout; graph, observer, retained-verdict and maintenance-memo paths are unchanged. This doesn't enlarge the verdict struct, change hashing or format checks, or alter persistent records. The exact digest/length pairs, scope accounting and live tables are retained.

[MA1769](../MA1769/) measured ~35% less allocation and 13–14% lower median full-stats time for two wide 158-row fixtures, not for all stores. [MA1768](../MA1768/) found mixed wall times for small and inline manifests, motivating the guard. Final DF79 checks compared borrowed and prior whole reports and each native row; small/JSON/inline controls stayed on the old representation. Standard memo, authority-accounting and relayout checks, producer identity, five focused/four race checks and both Linux builds passed.

The optional focused test uses the LR581 source tar in `../tmp/ssa.tar` (raw/input.log). No pack or manifest format change and no merge to the development branches.
