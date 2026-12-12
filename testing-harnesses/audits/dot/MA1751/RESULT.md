# MA1751: one refreshed authority inventory snapshot

Patch for DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Apply the engine patch with `patch --fuzz=0 -p1`.

Filter legacy records and copy live grouped keys from the same refreshed index snapshot, reserving the exact number of live winners. This replaces two temporary maps and keeps ordering, tombstones, refresh semantics, and on-disk records unchanged. The private group lock does not cover the subsequent sort.

[MA1747](../MA1747/) measured 88–90% fewer allocated bytes in the grouped-only inventory lanes and 15–35% in mixed lanes. Do not interpret this as a reduction in whole GC. The DF79 patch passed exact mixed/grouped/retired inventory comparisons, normal lifecycle (including reopen), concurrent group checks, producer identity, five focused and four race tests, exact patch application, and both Linux architecture builds.
