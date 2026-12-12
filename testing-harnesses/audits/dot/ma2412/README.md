# MA2412: bounded selection for flat first pages

MA2408/MA2411 avoid collecting tuples before a late cursor, but a large flat first page still sorts every candidate. Compare a max-heap retaining the exact smallest K+1 tuples (the extra entry proves truncation), either after releasing the existing snapshot lock or while collecting under that lock. This leaves any delimiter/group traversal on the existing full-sort path. Keeping candidates after the lock reduces sort work without increasing time holding the lock; bounded collection may reduce bytes substantially but can move comparison work into the shared lock. Do not infer foreground latency from the method microbenchmark. Measure overall time, allocated bytes, and the actual collection interval separately.

The zero-cap and bucket checks remain, and the final sequence and compound markers are identical to a full sort. Use existing signed marker, grouped, same-key and restart tests; no schema, auth or write-lifecycle change. This is a trial, not a default or a port.


The first launcher used the pre-rename test selector and did not execute either required test. The coverage check stopped that launch before benchmarking or a successful final receipt; the corrected selector runs both named tests.


## Result

The exact matrix and ten genuine signed marker/group/restart cases passed. With the same 65,536-entry fixture and a 1,000-entry flat first page, median method time was 27.8 ms for full sort, 6.69 ms for post-snapshot bounded selection, and 3.83 ms for bounded collection. The latter allocated 35.1 KB versus 2.79 MB for the other two. In this isolated first-page control its collection interval was 3.66 ms versus 6.38 ms for full sort. That interval excludes time waiting to acquire the lock; it is not writer p95.

Late flat pages already had fewer candidates. Under-lock collection there used fewer bytes but took 3.11 versus 2.83 ms in the collection interval, so a first-page result does not authorize a default for late pages. The grouped route continues to use the same full sort. MA2415 measures scheduled writer wait separately; no bounded policy is selected until that control and the initial page scope are checked.
