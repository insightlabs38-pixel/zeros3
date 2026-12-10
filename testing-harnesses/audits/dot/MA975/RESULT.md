# MA975: signed SQLite holdouts confirm the short buffer; synchronous remains a candidate

Two newly generated integrity-checked SQLite archives, five counterbalanced rounds per arm. Unchanged code, 16 KiB-gated bounded async, and 16 KiB-gated bounded synchronous each served the same real native route and range headers. All 2,160 signed requests matched; whole-native controls matched. Ratios are candidate/fixed stage.

| Page size | Lane | Alloc bytes async | Alloc bytes sync | Wall async | Wall sync |
|---|---|---:|---:|---:|---:|
| 1024 | mixed-control | 0.592 | 0.592 | 0.884 | 0.762 |
| 1024 | short-16k | 0.388 | 0.382 | 0.828 | 0.702 |
| 1024 | sparse-4k | 0.194 | 0.190 | 0.701 | 0.574 |
| 1024 | wide-64k-control | 1.003 | 0.996 | 1.089 | 0.975 |
| 4096 | mixed-control | 0.582 | 0.577 | 0.648 | 0.652 |
| 4096 | short-16k | 0.369 | 0.363 | 0.851 | 0.681 |
| 4096 | sparse-4k | 0.202 | 0.200 | 0.674 | 0.620 |
| 4096 | wide-64k-control | 1.000 | 1.000 | 1.051 | 1.054 |

The async arm reduced signed 4 KiB allocation from 326,661 to 63,290 bytes and from 329,720 to 66,741; timing also favored it on both. The synchronous arm can go somewhat faster on short requests without materially saving more memory. The mixed overflow workload's wall time is approximately tied between the two candidates, with different tail samples; wide controls use the incumbent route. Select the already qualified async MA974 patch as the lower-risk option. Assess synchronous separately with real concurrent signed peers before any recommendation. No WAN or device latency claim.
