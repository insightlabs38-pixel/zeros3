# MA1806: qualified shared bounded ranking for offline and online pack selection

Standalone superset of MA1797, pinned to DF79 commit `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1` (engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`). Adding normal online count-limited selection preserves fully-dead-before-live priority, score ties, and exact deferred-source accounting. The byte-budget branch and space-floor checks are unchanged. Only eligible lists of at least 128 candidates and caps at most 256 / one eighth use the bounded version. No format or configuration changes.

MA1803 measured the whole online selection call on 192 actual packs (including eligibility/usage/space checks, excluding reachability mark and replacement) at cap 8: 154.5→114.0 µs with 1,624 B extra allocation. The unchanged cap32 fallback gives a measure of timing variance. The native qualified test matched ordered selection/report fields at 1, 8, 16, 32 and unlimited plus held packs. Six focused tests, five race checks, zero-fuzz application, one regenerated producer stamp and both Linux architectures passed. This is not a whole maintenance throughput claim.

Use this instead of applying MA1797 a second time; it includes that offline improvement.
