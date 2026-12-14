# MA3128 · Does releasing the namespace mutex help real archive contention?

MA3110 proved an older generation stays readable on disk after a
concurrent successor publishes. Keep the mutex-preserving MA3122
projection as the reference. Investigate only after the port has a
complete receipt. Compare validated generation capture against
stock and itself, with signed retained-version descriptions alongside
ordinary writers and a background generation consolidation.

Use both the default page cache and an explicit uncached control,
short and deep histories, and equal stream concurrency. Preserve
exact archive/current descriptors, the missing-version status,
stale-damage routing, close behavior, and content after reopen.
The injected delay in MA3110 proves a lifecycle property, not
foreground p95. Hold the lock change if the normal-cache workload
does not benefit or changes the correctness premise.
