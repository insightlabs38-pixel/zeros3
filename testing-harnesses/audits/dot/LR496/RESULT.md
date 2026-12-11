# LR496: grouped reads remove the apparent stable-curl gain

Test-only observation adds successful packed runs to the single-record hook. 23,040 exact signed 4 KiB reads across both real-release cohorts; one offline repack per cohort, deep verification, two chunk-cache controls on the same new files. In the normal-cache stable holds, the observer now reports 4.03 MB curl and 2.06 MB nginx+jq, versus the earlier callback's 19 KB and 15 KB. With the application chunk cache disabled, the same holds report 22.74 and 11.11 MB; wrapped bytes can legitimately exceed the returned 5.90 MB due to full record reads. No device bytes or latency are inferred.

| Holdout and cap | Normal-cache old-ID | 256-digest projection | 4,096-digest projection |
|---|---:|---:|---:|
| Stable curl, 4 MiB | 63.69% | 63.45% | 62.18% |
| Shifted curl, 4 MiB | 29.84% | 35.63% | 26.78% |
| Stable nginx+jq, 2 MiB | 59.25% | 74.79% | 68.15% |
| Shifted nginx+jq, 2 MiB | 60.23% | 78.54% | 56.31% |

Coverage is of observed packed-read bytes by a hypothetical warm set. The early 4 MiB stable-curl result does not survive the fuller trace. At 2 MiB the nginx+jq result is promising but the projected set spent 1.77 MB versus the baseline's 1.41 MB. At 4 MiB all nginx+jq output fits. In the cold-application-cache shifted nginx+jq contrast, 256 digest counters cover 95.04% but 4,096 cover 39.31%, so more history can hurt when the workload moves.

Keep this experimental. To distinguish prediction from simply filling unused space, add deterministic cold-fill and multiple seeded cache placements as baselines, and report both coverage and occupied bytes. [All cap, cohort and cache results](summary.log); [method](METHOD.md).
