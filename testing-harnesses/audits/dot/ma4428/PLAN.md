# MA4428: integrate ordered-slot cache with existing placement lifetime
Condition native execution on completed MA4426. Cache only for the live
graph, same immutable pack state, and at least 256 slots. On the first sort,
avoid cache setup for heavily excluded epochs; duplicate keys fall back.
Reuse existing placeCache lifetime, so do not add a second long-lived pin
on retired pack snapshots. Recheck T0 and chosen indexes on every use.
Differential on a 280-pack signed fixture. Standalone and unsealed; not
stacked on MA4422's quiet classification fast path.
