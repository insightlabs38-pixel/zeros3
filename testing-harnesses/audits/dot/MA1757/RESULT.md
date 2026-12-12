# MA1757: keep oldest-first compaction, sort only its victims

DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Apply the engine patch with `patch --fuzz=0 -p1`.

Eligibility and damage accounting stay under the existing group read lock. Once the same victims are selected, they are sorted by the persistent group sequence immediately before rewrite. No threshold, victim order, verification, format or publication step changed. Healthy and sparse layouts no longer sort every group.

[MA1755](../MA1755/) compared the exact ordered selection across 0, 9, and 135 native victims; selector allocations dropped substantially even in the dense case. This is not a claim about whole-GC performance. The clean patch passed five focused checks, four race checks, concurrent group and mixed-roster lifecycle tests, native no-op and rewrite/reopen controls, producer identity, and Linux amd64/arm64.
