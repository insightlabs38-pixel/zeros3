# Retention plan descriptor allocation across many small keys
HistoryRows returns a newly owned map of shared immutable
row slices. MA3620 avoids copying the rows when possible;
the planner still allocates one extra slice header per key.
Test reusing only the owned map's slice headers after
recording full history counts. Preserve sorted key order,
selection and exact result preallocation. Compare keep-all,
sparse, normal and wall-clock-step shapes under two stock
arms, then actual prefix-scoped archive/prune/reopen.
Do not mutate any returned shared row or its backing array.
