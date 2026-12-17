# MA4682 complete: actual native pack proof with less scratch

DF121/122 owner `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`. Each test
used one or two real pack files produced by the DF122 sealed-carry fixture.
The test-only sized verifier used the same index, record headers, full
body SHA and logical payload checks. The exact pack IDs, entries, and
hash over emitted logical and stored bytes matched normally and under race.

Median cumulative allocation (MB, six complete scans of each pack set):

| Pack fixture | Stock A | Sized | Stock A2 |
| --- | ---: | ---: | ---: |
| Plain/DEFLATE | 5.44 | 2.63 | 5.44 |
| Cold/native | 10.49 | 5.89 | 10.50 |
| Raw full-verifier control | 4.78 | 3.41 | 4.79 |
| Mixed/preset | 4.85 | 1.96 | 4.80 |

Race allocations were also below both stock medians in all four shapes.
Wall results were not uniform across both controls; no throughput,
physical I/O, or RSS claim. The raw control exercises the full verifier,
not DF122's unchanged all-raw fast gate. This is a screen; [MA4688](../ma4688/PLAN.md)
qualifies a clean patch with full-size raw/blocked records and existing crash checks.
