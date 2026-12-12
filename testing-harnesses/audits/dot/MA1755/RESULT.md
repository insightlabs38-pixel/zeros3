# MA1755: sort only the groups that compaction will rewrite

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Stock sorts all group sequence numbers, then checks which groups qualify as victims. The alternate checks qualification under the same read lock, and sorts only victims by the same persistent, oldest-first sequence. This doesn't change damaged-group handling, record order, or compaction choices.

Actual grouped inventory from 576 pinned objects. Selection tested across no, sparse and dense victim phases; the 512-byte fixture is deliberately tiny and the phase thresholds were 0.30/0.55/0.75, respectively. Nine interleaved pairs, 32 repeated selections per measured row, exact pointer/sequence and damage tally comparisons. A real native compaction followed by reopen kept all expected survivors exact.

| Native group count / victims | Selection bytes allocated, stock → filter first | Elapsed µs per 32 selections |
|---|---:|---:|
| 96 / 0 | 67,328 → 0 | 141 → 25 |
| 100 / 9 | 75,264 → 6,144 | 137 → 32 |
| 136 / 135 | 202,240 → 67,584 | 291 → 249 |

This is selector cost, not whole garbage collection or a compaction-threshold recommendation. Preserve the optimization if standalone normal and concurrent group qualification passes; don't infer from the scaled fixture how often production groups are reclaimable. Add the adjacent test and apply the test-only patch against pinned DF79; `go test -short -v -count=1 -run '^TestMA1755GroupedCompactionSelection$'` serially.
