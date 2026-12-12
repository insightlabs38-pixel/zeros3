# MA1777: one DF79 storage-stats portfolio patch

Pinned `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Apply `df79-storage-stats-portfolio.patch` with `patch --fuzz=0 -p1`. This bundles MA1767, MA1770 and MA1774 with one producer stamp; do not stack it on the three standalone versions.

- Count pin/delta pieces directly as binary digests and lengths.
- Read validated wide loose binary manifest rows in the short stats scope, leaving other manifest paths unchanged.
- Stream the ordinary flat manifest directory only while it remains confirmed and unchanged; keep the original directory walk for other layouts or errors. Two-level loose chunks stay on the old walk (MA1776).

All six focused checks/five race checks passed, including core scope totals, verified authority components, native flat fallback and the original graph memo boundary; Linux amd64/arm64, producer and zero-fuzz checks passed. The optional exact Go controls are included, and the MA1770 one uses the native source tar in raw/input.log. [MA1775](../MA1775/) measured 7% fewer allocated bytes in a mixed whole-report replay. Its combined timing was not additive; do not claim a serving-speed benefit or new physical storage savings from these accounting optimizations. No format change or production-branch write.
