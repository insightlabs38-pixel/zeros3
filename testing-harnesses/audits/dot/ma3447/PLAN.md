# MA3447: price an extent budget before selecting sparse repair
MA3442 showed a real allocated-block win for sparse quarantine, but the
1 MiB time result reversed. Compare buffered streaming, unbounded extent
copy and an experimental bounded plan on actual owner recovery with
one-hole and deliberately fragmented input distributions. The bounded
arm plans before staging physical bytes, caps extents at 64, checks a
4 MiB floor and requires at least half the range to be holes. Track
exact restored/quarantined bytes, physical allocation and time. A dense
fallback is not called a storage win. Hold policy if the cap forfeits
valuable storage conservation without a reliable cost avoidance.
