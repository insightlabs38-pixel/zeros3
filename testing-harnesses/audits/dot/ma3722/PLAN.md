# MA3722: bound idle root-cache FIFO tickets under ordinary replacement

The earlier MA1131 identified an old ticket evicting a freshly reopened
root. Recheck the current owner and price the distinct quiet-cache case:
root replacement/drop can append tickets while live charge remains below
the eviction limit, accumulating uncharged queue entries indefinitely.

Compare stock with a narrowly scoped admission ticket and periodic
compaction only when stale tickets exceed the live roster plus 256.
Use the root-only order key's existing digest slot, no wider queue entry.
Ensure stale tickets do not change FIFO order across root, representation
and derived entries. Clear popped key slots to release old UUID references.
Keep lookup signature checks, entry charges, on-disk state, API and reset
behavior unchanged. Measure retained queue capacity, cumulative allocation
and time separately. Check authentic atomic publication + signed read
under ordinary/race, steady-state churn, and replacement at eviction.
