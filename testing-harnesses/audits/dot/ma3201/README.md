# MA3201 · Advisory packed hints survive a lost reader safely

Using MA3200's exact read-only experiment, opened and verified the
real packed cache, then closed its handle while retaining the in-memory
presence index. Removed loose fallback copies from their original
paths for the test. The optimizer still saw actual advisory positives,
but zero packed reads succeeded. Every required option was regenerated
through the ordinary authoritative cache-miss path.

| Scope | Advisory hits | Option misses | Regenerated encodes |
|---|---:|---:|---:|
| curl | 18 | 18 | 54 |
| CMake | 16 | 16 | 48 |
| libarchive | 38 | 38 | 114 |

All three graphs matched the original exact digests in both normal
and race. On the following pass the regenerated loose cache served
the same graphs with zero encodes, and live data remained exact.
No production engine change. Presence hints do not authorize cached
results without normal frame validation.
