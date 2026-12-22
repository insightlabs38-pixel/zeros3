# Remote-tier verification admission: phase attribution (DF98/F39 follow-through)

**Baseline and design screen only.** On exact DF135 plus rolling27 engine `2defbf01c6ddb25fe6657fde6744ff5ae271bee9`, repeat the owned loopback test from unit035: 20 distinct 1.2MB objects, 8MiB persistent disk page cache, 2MiB memory cache, hot set of four objects. All exact reads and native `Verify(true)` passed.

Instrument only phase boundaries and disk page offers. No changes to requests, admission, eviction, verification, or completion. In-flight prefetch can carry across adjacent phase snapshots; counts are observed deltas, not independent external traffic attribution.

| Phase | GETs | Remote bytes | Disk writes | Disk evictions | Seed offers | Fill offers |
|---|---:|---:|---:|---:|---:|---:|
| Reachability | 20 | 24,005,664 | 1,440 | 17 | 1,440 | 0 |
| Pack/group verification | 0 | 0 | 0 | 0 | 0 | 0 |
| Whole-object verification | 119 | 24,025,672 | 1,480 | 21 | 0 | 1,480 |
| Representation/body verification | 0 | 0 | 0 | 0 | 0 | 0 |

Warm hot read was zero GETs; following exact hot read made 9 GETs/3,603,708 bytes and 74 disk hits. This is a local one-run characterization, not a WAN timing claim. Reachability seeding and whole-object demand/planned fills both displace cache entries; the older no-eviction seeding-only idea cannot address the second phase.

Next candidate should scope cold admission explicitly to a verification reader rather than all demand reads. The whole-object executor owns private `packHandles` and planned prefetch, which are viable propagation points. Distinguish transport background priority from admission priority. A pending page requested by a normal consumer must be promoted and shared, not refetched or suppressed; cold admission can evict other cold entries or use free space, not demand entries. Account for file-level granularity of the persistent cache, which complicates per-page heat. Preserve exact current verification, retry and invalidation pathways; do not use a store-global freeze or change cache identity. Test baseline/candidate with mixed hot traffic, cold scan, multiple rotating hot sets, finite budgets and disk pressure before acceptance.

Reproduce with `code/verify-admission.trace.patch` applied to exact rolling27, copy the lab Go test beside the native root tests, compile using `go test -c -tags df98lab` and select `TestBacklogDF127RemoteVerifyCache`. No external service or credentials used.
