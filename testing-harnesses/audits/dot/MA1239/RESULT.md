# MA1239: skip the binary–hex–binary offload liveness round trip

**Outcome: qualify direct binary usage; leave metadata-only point lookup optional.** Exact DF69/70. Offload only uses the reachability result to protect packs with live manifest records, yet stock materializes hex liveness maps and converts them back into tables. Mode 1 uses the native scan and already-built binary live set with the same full usage walk. Mode 2 additionally projects only manifest primary locations. No change to root observation, post-walk pack snapshot, or remote verification.

Five interleaved triples per 16 / 512 / 1,024-small-object cohort, eight dry offloads per arm. Each included two source releases, exact metadata pack sets, and byte-for-byte identical complete JSON dry reports. The large fixture also includes aliases, overwrite history, a snapshot and a multipart part. Mode 2 successfully applied all three plans on an authenticated local origin, verified whole uploaded bytes, passed 18 signed reads and deep Verify.

| Small objects | Median paired allocation, mode 1 / mode 2 vs stock | Median paired CPU, mode 1 / mode 2 |
|---:|---:|---:|
| 16 | 0.716× / 0.710× | 0.899× / 0.934× |
| 512 | 0.766× / 0.765× | 0.848× / 0.820× |
| 1,024 | 0.802× / 0.801× | 0.917× / 0.885× |

Mode 1 cut allocations in all 15 pairs. CPU did not improve uniformly and includes timing outliers. Switching the physical walk too saves very little additional allocation at these sizes. Qualify the narrow binary change on its own; use separate file-backed limits before considering direct or batched lookup. The dry-run `ObjectBytes` counter is zero by design, not a measure of configured source bytes.

**Overlap:** existing [MA1184](../MA1184/RESULT.md) already ports mode 1, and [MA1191](../MA1191/RESULT.md) includes it. The new parts here are the three-arm attribution, larger fixture, and mode 2 experiment. Do not apply this as an additive engine change.
