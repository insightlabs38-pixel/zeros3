# MA1709 | Binary reachability for exact cold-offload planning

Two valid DF77/78 native cold stores, 3,072 objects each: payload-only cold packs plus loose manifests, or moved cold packs holding live inline manifests. Compare stock hex-map round trips with direct binary liveness and the same root observer, metadata protection, cohort ranking and exact reports.

| Fixture | Plan candidates / kept for metadata | Allocated B, old → binary | Median warm CPU |
|---|---:|---:|---:|
| Payload-only packs | 2 / 0 | 10,714,432 → 8,199,088 | 26.23 → 21.96 ms |
| Inline metadata pack | 0 / 1 | 8,814,088 → 6,298,744 | 22.28 → 19.88 ms |

All 28 full dry plans and signed local survivors match. The dry plans issued no remote gets or puts. This reduces allocated bytes by about 23–29% without changing which packs are eligible. Native upload/verify/reopen and metadata protection qualification of the clean patch are separate; do not infer performance of network offloading.
