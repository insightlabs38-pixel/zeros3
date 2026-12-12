# MA2412: bounded selection for flat first pages

MA2408/MA2411 avoid collecting tuples before a late cursor, but a large flat first page still sorts every candidate. Compare a max-heap retaining the exact smallest K+1 tuples (the extra entry proves truncation), either after releasing the existing snapshot lock or while collecting under that lock. This leaves any delimiter/group traversal on the existing full-sort path. Keeping candidates after the lock reduces sort work without increasing time holding the lock; bounded collection may reduce bytes substantially but can move comparison work into the shared lock. Do not infer foreground latency from the method microbenchmark. Measure overall time, allocated bytes, and the actual collection interval separately.

The zero-cap and bucket checks remain, and the final sequence and compound markers are identical to a full sort. Use existing signed marker, grouped, same-key and restart tests; no schema, auth or write-lifecycle change. This is a trial, not a default or a port. Pending.


The first launcher used the pre-rename test selector and did not execute either required test. The coverage check stopped that launch before benchmarking or a successful final receipt; the corrected selector runs both named tests.
