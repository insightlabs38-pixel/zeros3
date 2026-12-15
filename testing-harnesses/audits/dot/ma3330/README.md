# MA3330: DF99/100 prune planner fully protected

The no-selection rule skipped the copied sort input and used
zero allocated bytes instead of 1,441,792 B on 180,000
fully protected in-memory entries (median 1.23 ms to 221 ns
for that selector only). A real 192-key/four-version store
plan saved 6,144 B in every fully protected trial with and
without an age cutoff (43.4 KB to 37.3 KB, about 14%).
Timing of the full plan was mixed. Allocation in the
384-selected-row control stayed 100,760 B.

Ordinary and race produced exactly the same native plans. The
ordinary shuffled controls kept original inputs and output
ordering. Hold the separately tested no-copy sorted slice:
shared backing ownership is not warranted. Only the fully
protected shortcut advances to [MA3345](../ma3345/PLAN.md).
