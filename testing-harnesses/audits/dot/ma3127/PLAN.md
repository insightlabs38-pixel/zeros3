# MA3127 · Release warm-block scratch before later planner phases

The last target block has no next block to clear `preEst` and the other
warm maps. Short rankings can leave their locality-zero programs there
even after the job consumed its other references. Audit the real graph
before and after finishing delta candidate generation. Only release
transient warm state after its last consumer, before representation
generation or solving. Keep retained apply options and every verified
estimate, objective and published byte identical.

Compare actual prior/current option graphs and count unique retained
raw descriptor arrays plus compact arrays. Do not infer RSS or peak
heap from charged array bytes. A production patch requires a second
gate on real mixed, cold and reused plans.
