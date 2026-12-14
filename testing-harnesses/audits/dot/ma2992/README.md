# MA2992 · Relaxed churn guard captures partial interleaving too

Eight paired native runs per clustered, 10%, 25% and fully
interleaved layout, with strict/relaxed guards and exact A/A.
128 signed responses and the DF93 candidate oracles matched.
The one-fifth threshold selected the 25% and fully interleaved
lanes but did not reorder clustered or 10% lanes.

| Lane | Stock → relaxed actual pack opens | Relaxed paired CPU | A/A CPU |
|---|---:|---:|---:|
| Clustered | 128 → 126 | 0.907× | 1.042× |
| 10% | 854 → 850 | 0.872× | 0.867× |
| 25% | 2,062 → 126 | 0.872× (6/8 lower) | 1.013× |
| Full interleave | 7,201 → 128 | 0.503× (8/8 lower) | 0.848× |

The minor unselected-lane open differences reflect concurrent
read scheduling, not reordering. Relaxed allocation was 0.939×
partial and 0.770× fully interleaved, all eight pairs. Elapsed
was 0.947× partial and 0.578× fully interleaved. Keep guarded
selection only; no unconditional reorder. MA2993 qualifies the
clean read path and actual concurrent rollover separately.
