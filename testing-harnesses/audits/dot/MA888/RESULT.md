# MA888: a rebased typed SST cache still needs a peer-tail control
10,752 exact native ranges on DF64+MA879 with eight SSTs and real SQLite, CARv2 and Parquet peers, mixing cold newcomers and phase changes. Typed plans use the existing shared cap with a one-quarter SST ceiling and conservatively charge retained head or fallback capacity. Input and route receipts matched; no total cap was crossed. Existing parsed-object counts at measured boundaries stayed equal in all twelve pairs of lane/budget categories.

| Budget | Changing-hot CPU / peer wall | Post-scan CPU / peer wall | Mixed CPU / peer wall | Peer-only peer wall |
|---|---:|---:|---:|---:|
| 8 MiB | .382 / 1.090 | .514 / .985 | .935 / .967 | .971 |
| 16 MiB | .258 / .813 | .467 / .981 | .891 / 1.052 | 1.018 |
| 96 MiB | .303 / .993 | .401 / .897 | .669 / .981 | 1.032 |

Ratios are paired by seven trial rounds against no typed plans on the same already split-parse base; peer wall is summed non-SST per-request time, not a p95 or a separate CPU counter. An 8 MiB changing-hot run improved SST-heavy total CPU but peer timings favored the candidate in only 2/7 rounds. These outcomes justify a separate concurrent signed control, not a default rollout. [MA891](../MA891/PLAN.md) checks that latency specifically. No runtime configuration changed.
