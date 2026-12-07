# MA477: eager cache can lose under real-value churn

**Completed guarded-vs-baseline study; MA471 not selected.** Read 96 native physical Parquet representations generated from real ISOLET5 values. Every width has 32 distinct authenticated recipe IDs. Both ABBA process orders exercised 4/12 MiB cache caps and three read patterns at each width; each source passed 5,616 byte-compared ranges, including shorter ranges on the 16-column file. No 16-column object entered the derived cache. All 32 128- and 617-column objects were eligible and cached on immediate second reads.

Median allocated-byte savings; negative value means more allocation than no derived cache:

| Width | Cap | One pass | Adjacent two reads | Hot set plus scan |
|---|---:|---:|---:|---:|
| 128 | 4 MiB | −3.6% | 9.6% | 6.2% |
| 128 | 12 MiB | −3.7% | 9.6% | 8.2% |
| 617 | 4 MiB | −5.4% | 23.0% | −10.8% |
| 617 | 12 MiB | −5.5% | 22.6% | 15.1% |

In the 617-column hot-plus-scan pattern, enlarged capacity changed derived hits from 4 to 24 of 60. At 12 MiB the measured post-sweep total cache charge grew from 5.12 to 12.24 MB, excluding other application memory. This is consistent with [MA476](../MA476/README.md) on cache pollution and shows the effect on an actual shared parsed/derived cache. Host time was noisier, including in the unchanged narrow lane; do not infer speed from allocation alone. Keep the guarded cache as reusable evidence, not a default; test admission strategies separately, against the now-selected [uncached allocation improvement](../MA474/SELECTED.md).
