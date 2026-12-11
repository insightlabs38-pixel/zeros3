# MA1302: benchmark the qualified prune planner, not only a prototype

Both arms use the exact MA1298 engine with the cheaper shared full
history decoder. The baseline recreates the older map/sort plan on
that same decoder, making this a conservative comparison. The other
arm calls production PlanHistoryPrune. All 240 live/checkpoint cells
had identical complete reports and serialized journal frame bytes.

| Persisted lane | Bytes per plan, legacy → clean | Median ms |
|---|---:|---:|
| Wide, 1,024 selected | 1,122,206 → 556,078 | 1.256 → 0.494 |
| Deep, 1,064 selected | 868,572 → 543,408 | 0.784 → 0.484 |
| Curl-name holdout, 1,014 selected | 968,156 → 552,112 | 1.216 → 0.557 |
| Wide, no selection | 623,916 → 442 | 0.806 → 0.112 |
| Deep, no selection | 353,386 → 442 | 0.470 → 0.055 |
| Curl-name holdout, no selection | 468,602 → 666 | 0.594 → 0.074 |

Controls cover point, prefix/age, selected versus no-op, and live
overlays. Timing is measured before durable appends and includes
plan formation, not whole application or physical disk reclamation.
No change in stored data, format or default. The separate 4,096-key
checkpoint holdout follows from these results.
