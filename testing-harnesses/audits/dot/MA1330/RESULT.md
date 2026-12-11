# MA1330: qualified integrated prune decode optimization

This is the clean cumulative patch on the exact DF69/70 source, or
an additive patch on exact MA1327. It keeps the qualified no-copy
memo cleanup and selective checkpoint reification, adds typed live
frames with the same validation as replay, and only borrows a JSON
buffer through the synchronous durable commit. Compatibility and
frame boundaries are unchanged. Use the cumulative form instead
of applying the separate cumulative variants on top of one another.

The four-arm MA1329 durable test found 36.91 → 18.62 MB and
40.96 → 25.51 ms on 34,560 IDs; the wide checkpoint used
8.87 → 5.96 MB. Both outperformed the isolated changes on
allocation in all timing pairs. All 48 journals and reopens
were exact. These results are for the pinned DF69/70 baseline.

Nine focused groups passed both normally and under race, covering
typed/legacy frame equivalence, replay, crash boundaries, shared
and restored roots, memo state and producer identity. Both Linux
architectures built; producer keys stayed identical. Both patch
forms reconstruct the same engine with zero fuzz. A separate
qualification against integrated DF71/72 is next.
