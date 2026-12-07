# MA281: stream segment group locator queries in bounded windows

**EFFECTIVE on large known-record groups.** The group writer had copied all digests into a growable slice and materialized all lookup results before deciding what to append. It now borrows digest pointers from request-owned records, keeps one immutable locator snapshot and processes the native eight-way windows in order. It retains the same duplicate arbitration, first eligible record, payload-size rejection and packed-presence policy; file write and fsync still happen only after acceptance is complete. There is no new concurrent locator or on-disk structure.

| 640 full native known-record commits per cell, distinct/duplicate | Wall / stock | Stock A/A | Cumulative heap old → candidate |
|---|---:|---:|---:|
| 7 candidates | .825–.871× | .822–.947× | ~.205→.205 MB |
| 64 candidates | .969–1.060× | 1.009–1.078× | .205→.205 MB |
| 257 candidates | .315–.379× | .903–1.023× | 20.03→.205 MB |
| 1,024 candidates | .353–.364× | 1.034–1.050× | 68.28→.205 MB |

Known-record controls used full native group commit replay with unchanged body bytes, native locator membership, and zero additional submitted records. Pure lookup ablation separately distinguishes distinct hits, repeated hits and misses. De-duplicating all query keys with a hash map helps the large repeated lane, but badly hurts ordinary distinct/miss cases; no such policy was selected.

Exact normal, native failed-batch/rollover/recovery/group and reader-over-seal race checks, standalone build/vet and DF45 identity passed. Not a universal small-PUT throughput claim; tiny measured allocations and device fsync costs differ from these memory-heavy known-record groups.
