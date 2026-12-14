# MA3283: Bounded selective dependency index preserves the sparse gains

Try a selective index for up to 4,096 distinct declared digests,
and reserve adjacency using declarations that actually resolve
to live jobs. Fall back to the full compact arena if the selective
index would grow beyond the cap. Sets below 8,192 jobs keep the
stock graph. Both normal and race matched 180 complete orders
plus the owner's graph reference, including cyclic and duplicate
job/edge cases.

| 262,144 jobs | Stock / always-full compact / bounded selective allocation |
| --- | ---: |
| Sparse dependencies | 35.94 / 25.21 / 4.36 MB |
| One widely shared base | 57.06 / 40.98 / 11.52 MB |
| Declared base not live | 35.93 / 25.19 / 4.19 MB |
| Mixed dependencies | 46.19 / 41.95 / 42.61 MB |

At 262k jobs, adaptive vs always-full medians were 22 vs 62 ms
(sparse), 36 vs 55 ms (wide), 136 vs 132 ms (mixed). At 65k mixed,
adaptive cost 22.6 vs 18.0 ms always-full despite both beating
the stock median. This bounds the failed-guard cost, not a claim
that adaptive always wins. Allocations and exact order are the
robust claims. The workload is a planner fixture, not a whole-body
reconstruction or real store latency benchmark. Hold the variant
until measured against an actual dependency distribution.
