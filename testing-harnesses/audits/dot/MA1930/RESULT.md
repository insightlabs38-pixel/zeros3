# MA1930: Recycle scratch for already-disposable run directories

Forty-run frozen generation, normal newest-32 retained directories.
Four fresh-process sets. The old eight runs use private raw and
decoded scratch, then return with no directory just as before.
Reusing the body reader resets its underlying input every run.
All forty sampled lookups, file digests and retained directories
were exact in all twelve query opens.

| Variant | Allocated MB | CPU ms | Wall ms |
|---|---:|---:|---:|
| Existing | 5.07 | 49.93 | 47.24 |
| Private directory scratch | 3.37 | 40.91 | 39.49 |
| Also reuse bounded body reader | 2.91 | 39.94 | 38.85 |

The complete scratch variant used ~43% less total allocated and won
CPU in all four pairs, with some stock timing variance. This is a
native generation-open cohort, not retained RSS or production
request latency. The actual proof still validates every byte.
Separate verify-only and query-lifetime regressions follow in the
clean qualification.
