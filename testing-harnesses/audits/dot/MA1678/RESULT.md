# MA1678 | In-flight only timestamp sharing is not a general win

Avoid persistent caching and coalesce only matching immutable manifest reads which overlap in time. The leader runs the existing verified lookup and the waiter receives the same result; there is no entry after completion. Compare one/two/eight concurrent LIST clients and mixed listing/GET on the same native store. All 3,192 independently signed responses match.

Eight-list median trial p95 improves 22.65 → 16.27 ms, but the same cohort takes 109.57 → 128.63 ms wall and 207.63 → 244.80 ms CPU; total allocation rises 100.96 → 115.97 MB. Two-list p95 worsens 3.43 → 3.95 ms and mixed cohort wall worsens 33.32 → 36.88 ms. Sharing can improve the synchronized tail while degrading throughput. Between the added locking/allocations and mixed workload result, do not promote this prototype.
