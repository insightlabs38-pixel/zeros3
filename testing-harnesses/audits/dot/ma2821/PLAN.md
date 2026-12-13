# MA2821: allocate carry-family buckets from the counts already needed for selection

Keep dictionary qualification, first-encounter ordering, residual order and
every row unchanged. Separate the key for a present dictionary-less record
from an absent record. Sum logical, stored and row count on the same lookup.
Allocate exact final group capacities when the split is real; when nothing
qualifies, reuse the current group without copying it. The only caller
already owns its ordered candidates, and builds packs from the rows without
writing them.

Measure densely qualifying, fully fragmented and one large group plus tiny
groups. Compare every output to the untouched planner. Native DF46/DF47
carry/replay tests are controls, not a cold-tier throughput claim.
