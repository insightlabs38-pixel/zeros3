# MA1937: Reuse private buffers across a posting query's runs

Read validated bounds, binary-search entries, and scan bodies into
one private buffer per query. A temporary ordered ID list is
consumed before the next run may reuse its storage. The returned
result does not alias scratch. Generation proofs, cache policy,
format and I/O bounds are unchanged.

| 768 queries, 40 normal on-disk posting runs | Baseline CPU ms | Scratch CPU ms | Baseline / scratch allocated MB |
|---|---:|---:|---:|
| Mixed hits/misses | 33.44 | 22.64 | 24.84 / 10.47 |
| Deep repeated matches | 14.37 | 10.01 | 6.30 / 3.85 |
| Sparse misses | 12.18 | 11.06 | 6.41 / 3.90 |

Six rotated repeats. Each result must equal the stock ordered list
with exact deduplication and retirement. Includes historical runs
whose directory isn't resident, different limits, and oversized
bucket upper-bound traversal. This is the posting-query phase, not
signed HTTP request or device throughput. Follow-up qualification
keeps this independent of changing how partial ID lists are merged.
