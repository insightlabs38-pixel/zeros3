# MA1972: Validate retained-plan savings with real object copies

A real ZeroS3 store used 730 CopyObject destinations and
planted independent base and target snapshots. Their verified
plans have 140,352 and 142,006 chunk occurrences, collapsing
to 164 and 177 unique entries.

Five rotated pairs retained exactly the same inventories.
Post-collection live heap for the plan pair fell from 11.57 MB
to 0.84 MB when detaching the high-capacity backing arrays.
Cumulative allocation was effectively unchanged at 119.17 MB,
and CPU did not improve consistently. This is live plan
retention, not peak RSS or physical storage reduction.
