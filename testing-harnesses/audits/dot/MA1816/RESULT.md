# MA1816: qualified read-only pack batch views

Standalone patch on pinned DF79 `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Form capped read-only batch slices over the already ordered candidates. Target crossings, the minimum-size tail, deferred records, and all records' order are unchanged. Caller audits cover compaction, replacement plans, and tier writes. No on-disk, API, or configuration changes.

MA1813 reduced real repack allocated bytes ~5–7% in two 32,768-record fixtures. This standalone patch passed 60 exact split/merge/defer comparisons, real compact/rebalance/repack ordering tests, identical serial/pipelined output, six focused tests, five under race, and Linux amd64/arm64 builds. Exact zero-fuzz apply and source-only producer stamp.

Reproduce with the root test in this directory and the MA1813 native performance fixture.
