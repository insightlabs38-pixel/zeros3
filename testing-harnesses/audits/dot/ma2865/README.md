# MA2865 — Bounded identity overlap buys dense reopen wall time at a cost

Compared already-fenced dense reopen against two and four fresh local
identity readers. All 126 signed ranges, deep verify and exact physical
pack bytes matched. Reader workers shared only a frozen identity map,
returned observations to a private slice, and committed in original
order after join.

| Fresh reader arm | CPU vs fenced | Wall vs fenced | Allocation vs fenced |
|---|---:|---:|---:|
| 2 workers | 1.053× | 0.739× | 1.178× |
| 4 workers | 1.097× | 0.752× | 1.178× |

Both won all seven wall pairs, neither dominated cost. Two readers
are the useful direction if low serial startup latency matters, but
do not add a default or combine it with MA2864. This is warmed-OS,
fresh-engine identity on the 4,096-by-four fixture, not cold-media
or throughput evidence.
