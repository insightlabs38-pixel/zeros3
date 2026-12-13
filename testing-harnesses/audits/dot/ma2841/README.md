# MA2841: timed file-backed scan did not preserve a full locator win

Both arms scanned synced warm files opened and closed inside the
timed loop. Exact records were checked against the native disk worker,
with a separate lane adding the real locator builder.

| Native raw fixture | Scan CPU | Scan + locator CPU |
|---|---:|---:|
| 4,096 rows | 0.914× | 1.134× |
| 210,434 rows | 0.757× | 0.982× |

Both direct scanner cases were faster in all pairs, but allocation
was unchanged in the combined lane and the small locator case
regressed. The data do not establish a locator formation speedup,
full reopen speedup, or cold I/O result. Keep the measured metadata
byte savings separate from runtime evidence. [Summary](raw/summary.json).
