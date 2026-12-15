# MA3347: eliminate the map and re-sort of an already ordered history view

PlanHistoryPrune currently materializes a whole history map, sorts
its keys, and allocates a selection header per key before emitting
the result. The underlying pinned namespace view already emits keys
in byte order. Prototype collecting only selected groups, retaining
an exact output reservation and the original late-error result.
We still decode all matched rows, including fully protected rows.
Selection and archive cutoff rules except MA3345's covered no-op
case are unchanged. Price native wide, sparse and dense plans.
Watch longer generation pin lifetime under concurrent compaction
before any clean patch is selected.
