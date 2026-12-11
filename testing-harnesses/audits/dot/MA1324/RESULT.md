# MA1324: selective history reification through durable apply

This isolates MA1323's projected removal on the qualified MA1315
buffered base, without the separate streaming or typed-frame
experiments. All 24 independent store copies published identical
whole journals, yielded identical results, and reopened with
identical current values and surviving history.

| Case | Median apply alloc, before → after | Median apply time |
|---|---:|---:|
| 768 keys / 34,560 IDs / six frames | 36.91 → 26.37 MB | 40.05 → 36.55 ms |
| 1,536 keys / 4,608 IDs / two frames | 8.86 → 7.40 MB | 13.35 → 12.35 ms |

The candidate allocated less in every timing pair in both lanes,
roughly 29% and 16% lower by median; wall favored it in 3/4 pairs
per lane. No first-frame live-heap change was measurable at the
pre-prepare hook. This is a checkpoint-backed local life-cycle
result, not a claim about all workloads. The engine port also has
to pass replay, ordinary crash boundaries, producer identity,
focused race checks, and both builds; no default was changed here.
