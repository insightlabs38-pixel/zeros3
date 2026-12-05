# MA50 exact authority maintenance
**EFFECTIVE for temporary allocations and exact ordering.** All physical storage receipts, revert behavior, and native rebase decisions remain unchanged. Selected components: streaming retire order, private reconstruction buffer, typed accounting, and bounded private rebase census.

| Isolated lane | Result |
|---|---|
| 65,536 mixed-depth bodies | 10.23 MB → 0 allocated, 56.42 → 10.53 ms for order only |
| Alternate stable buckets | 3.81 ms with 2.10 MB scratch at the same scale; not selected |
| Authentic CDC reconstruction | 10.23 → 6.56 MB/op; all 37 missing chunks restored in each native backend |
| Grouped physical accounting | 3,020 → 2,584 allocations; timing did not consistently improve |
| Rebase census, 512 records × 24 source-derived refs | 2.60 MB → 92.94 KB/op; isolated census, not end-to-end rebase |

Qualification: 175 independent order/error-cursor cases emitted 1,009,632 matched positions. Native authentic and synthetic histories in both loose and grouped layouts matched physical metrics and actual retirement order. Independent raw chunk and whole object SHA checks, full native rebase dry/apply receipts on a shared persisted physical fixture, reopen/resolved retained history, protected/incomplete-root and representation paths, focused race and standalone build all passed. The 1 MiB CAS batch control matched as well; the optional external eight-revision X9 replay was not run because its archived fixture was unavailable.

A stock-vs-stock negative control showed separate grouped store rebuilds can differ by a few bytes of touched pack size. The final comparison preserves all receipt fields and clones the same closed layout instead.

These changes do not save on-disk bytes or change admission, geometry, expiry, resource policy, or retirement proofs. The large order result is the ordering step before physical I/O, not complete revert latency. Ext4 and single-host timing results are preserved rather than extrapolated.
