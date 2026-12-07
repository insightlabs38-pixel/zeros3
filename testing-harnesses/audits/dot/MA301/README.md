# MA301: Native multipart reuse depends on part boundary geometry

**Measured; no engine change.** Instrumented digest-verified source spans and
existing serial/pipelined CDC reuse queries in nine signed native completions.
Every finish returned the stock multipart ETag and every GET matched the original object.

Native exact-span reuse / possible queries, by shape:

| Fixture | CDC-aligned split | Split +1599 B | Fixed 5 MiB split |
|---|---:|---:|---:|
| Random | 196/196 | 195/196 | 195/196 |
| Repeated | 60/60 | 20/60 | 60/60 |
| Mixed | 167/167 | 165/167 | 166/167 |

The shifted repeated case loses 40 of 60 identical intervals; a source chunk
is reusable only at the same start **and** length. Counts are observations of
span identity, not estimates of byte savings or throughput.

A hypothetical ring containing one, two, four or eight recent SHA-verified
source spans covered 152, 239, 804 or 1224 of 1224 native exact matches in order.
More entries added nothing in these fixtures. An eight-entry hit is not free:
it replaces a native cursor operation plus hex decode with state updates and
lookups. Misses must still use the existing fallback; no digest check was removed.
