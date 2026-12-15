# Do the wide lock fix and the direct XML allocation win compose?
Both patches act on the same signed path: faster XML may change
who gets CPU, so do not add improvements measured separately.
Compare original, repeated original, guarded lock-only, XML-only,
and both on 64, 2,048 and 4,096 durably created buckets. Ten
balanced-order rounds in normal mode and one smaller exact race
control. Compare fixed signed LIST / HEAD / durable PUT counts,
full XML hash and every post-write value. Measure allocations,
cohort completion and per-operation latency separately.
This is a factorial compatibility and decision test, not a clean
patch or a recommendation before actual native results.
