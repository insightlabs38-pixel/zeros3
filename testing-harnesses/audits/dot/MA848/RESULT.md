# MA848: actual cache timing exposes a clear hot-object counterexample
**11,520 byte-exact 4 KiB reads**, five rotated pairs per trace/cap. Compare the existing production whole-cache path with a private compact span oracle that does a manifest lookup, authority record and proof-ID check, and uses the engine streaming helper on each request. No network, scheduler/clock quotas, throughput or production deployment claim.

| 2 MiB cap | Source bytes ratio | Paired CPU | Wall | Allocated bytes |
|---|---:|---:|---:|---:|
| Uniform over 8 packs | .090 | .119 | .095 | .348 |
| 82%-hot | .483 | .554 | .456 | 1.622 |
| One hot object | 6.339 | 3.773 | 3.410 | 11.075 |

At 512 KiB the incumbent admits none of these objects under its existing half-cap rule; candidate CPU was .050–.060× and B .133–.152× there. That is not a comparison against an alternate incumbent admission policy. At 2 MiB, retain whole-object hits where they already win. The compact proof option is most promising for mixed/cold non-tail reads; it does not replace a well-hit whole-object cache. Per-request original stream buffers are a candidate cause of the allocation penalty; isolate that cost before recommending adoption.
[Paired summary](raw/summary.txt), [native receipts](raw/oracle.log), [working-set source-only controls](../MA847/RESULT.md).
