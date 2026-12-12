# MA2090: test actual program cache hits at the same byte budget
Use the MA2087 real release-derived compiled catalog with the native
DF42 cache, same first-sighting rules and exact reconstructed frame
operations. Force all-wide offsets as the old size control; alternate
with automatically narrow offsets. These are controlled reference
traces/budgets, not production S3 traffic or timings.

| Trace | Budget KiB | Hits wide → narrow |
|---|---:|---:|
| loop | 32 | 118 → 108 |
| loop | 64 | 193 → 251 |
| loop | 96 | 340 → 343 |
| loop | 120 | 349 → 445 |
| hot with churn | 32 | 399 → 424 |
| hot with churn | 64/96/120 | 449 → 449 |

The smaller representation improved hits in some regimes, not
universally. At 32 KiB on the scan, it admitted more programs (216
vs 204) and actually evicted more (192 vs 178). This may reflect the
existing one-eighth-of-budget eligibility gate, not a cache accounting
failure. MA2097 tests that mechanism independently before proposing an
admission change. Every arm stayed within its configured byte budget.
