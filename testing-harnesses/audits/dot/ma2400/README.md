# MA2400: exact optimizer partition construction without root sorting

In DF84/85, the union operation always links the larger representative to the smaller one, so the root is the earliest node in its component. Traverse nodes in ordinal order, assigning a component ID at its root and reusing it for later members. Compare the minimal direct grouping and a two-pass contiguous member slab (exact capacity per partition) against the original map and sorted root keys. Do not change unions, candidate edges, component sharing, ordering, joint-placement handling, or the solver. Compare exact ordered partitions and every reverse mapping; run existing real optimizer controls before considering a patch. Benchmark independent, grouped, dense giant, and cross-link lanes with 65,536 prebuilt nodes. Only partition cost is timed.


## Result

Ordered member lists, component IDs, and joint-placement ordering matched stock for every generated case. Independent BFS matched the smaller graphs. Both alternatives passed the existing compiled optimizer's dry/apply, prune, signed range and exact read/verification controls.

At 65,536 independent partitions, the slab used 5.13 MB instead of 21.03 MB, and 28 allocations rather than 66,122. The grouped lane had 8,192 partitions and used 1.50 MB instead of 3.41 MB (20 vs 24,695 allocations). In the giant and cross-linked lanes, each effectively one partition, it used 1.05 MB instead of 1.96 MB (6 vs 32 allocations). These are transient partition-stage Go allocations, not retained heap or whole optimizer memory. The medians for partition wall time were 79%, 34%, 32% and 4% lower respectively; isolated timing was noisy, especially the cross-linked control. The simpler direct grouping saved some bytes but retained many small allocations in the first two lanes.

Select the slab for standalone qualification (MA2403). It does not change connectivity, graph disposition, scope limits, optimizer policy, or persisted data.
