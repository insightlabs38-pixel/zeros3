# MA1304: 4,096-key checkpoint bounds the prune-planner scaling claim

Clean MA1298 engine; legacy map/sort and production planner both
use its shared full decoder when needed. The larger independent
fixture holds 4,096 keys and 12,288 historical rows after an actual
durable checkpoint/reopen. All 80 cells matched complete reports
and byte-identical prune frames (live and persisted, four scopes).

| Persisted scope | Allocated B per plan, legacy → new | Median wall |
|---|---:|---:|
| Bucket-wide: select 8,192 | 10,834,376 → 6,175,794 | 9.32 → 4.43 ms |
| Prefix/age: select 3,072 | 2,945,053 → 1,825,885 | 1.56 → 0.53 ms |
| Bucket-wide: select none | 5,117,789 → 445 | 6.95 → 0.80 ms |

Live overlay controls also held: bucket-wide selected allocated
7,197,069 → 5,848,050 B; no-op allocated 1,480,472 → 131,453 B.
The persisted no-op allocation estimate intentionally excludes
checkpoint creation, map states held before the run, and output
outside the plan. This is evidence about preparation at this scale,
not disk footprint, wire size, or durable apply throughput.
