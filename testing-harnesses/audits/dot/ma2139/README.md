# MA2139: Grouped compaction membership and repeated supersession

A ten-file curl scratch store builds a normal set of 128 KiB authority groups with repeated publications, then runs real grouped compaction across fresh clones. The four arms isolate dropping adjacent duplicate older-group IDs and checking outside membership only for a winning tombstone. Every arm preserves the winner offsets, the unique older-group sets, per-group live counts, compaction report and all object bytes after reopen. Each of 28 runs rewrites nine groups, copies seven frames and drops three tombstones.

- Coalescing adjacent duplicates drops 965 older-group slots to 60, and reserved slice slots from 1,568 to 104. Native full-open allocated bytes fall only 2.3%, with no consistent CPU win.
- Restricting membership checks to winning tombstones yields paired compaction CPU 0.736× stock (7/7), wall 0.899× (5/7), allocation unchanged. Combined wall is 0.828× (6/7), but this fixture deliberately concentrates overwrites on six keys.
- Keep exact group membership and per-frame decrements separate. No on-disk change. A broader holdout is needed before attributing an ordinary-workload wall-time win.
