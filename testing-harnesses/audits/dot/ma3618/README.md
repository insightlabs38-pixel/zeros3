# MA3618: drop the copied digest roster during memo eviction
Same selected digest membership and exact byte accounting.
Disjoint maps need no clone, with retry if the observed
memo changes while reporting a miss. A controlled new
memo arriving at that point is not overlooked. Temp-store
native archive pruning and exact reopen passed normal/race.

65,536 selected rows, eight native forget calls per sample:
- No memo: 16.78 MB to zero allocation.
- Warm disjoint: 41.96 MB to zero, about 38–40 to 9.55 ms.
- Warm sparse/dense: 41.96 to 25.19 MB; actual map copying
  remains for matching memo entries.
No change to which planned versions are invalidated on
partial failure. No whole-prune time or durable size claim.
MA3628 qualifies the clean exact candidate.
