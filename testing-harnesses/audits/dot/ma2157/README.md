# MA2157: Density-aware backing for grouped compaction

The patch keeps a bounded group scratch only for multiple sparse ordinary victims. Winning frames are cloned before overwriting scratch. Ordinary dense victims keep their exact read backing to avoid holding both the scratch and most of their bytes as clones. Reuse decoded entry backing where bounded; keep isolated or oversized reads on the previous path.

[MA2152](../ma2152/) isolated the memory tradeoff on real 1 MiB groups. The adaptive policy allocated 63% less on sparse victims and 22% less on dense, with exact reclaim reports and recovered bytes. The dense pre-append backing stayed roughly flat instead of rising on the always-reuse prototype. Dense wall time was mixed and is not a claimed improvement. No reclaim thresholds, checksums, winning frames or file formats change.

The standalone pinned DF81 patch produces engine `be5cd5872612b2c9bbda396b1a92ec78c2aa439d`; use instead of MA2147. It is independent of the MA2148 winning-tomb membership guard. Rebuild producer identity once for branch integration rather than stacking stamped artifacts.

Eleven focused tests and nine race tests passed, as did 144 exact proof/layout comparisons, 54 signed responses, both Linux builds and clean portable application. Tests include real online/cross-process grouped maintenance, legacy fallback and active-group compaction.
