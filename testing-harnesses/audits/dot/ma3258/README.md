# MA3258: Real foreground misses and optimizer misses move both ways

Exact MA3257 laboratory engine, a 32-entry shard with genuine
verified 4 KiB objects, signed serving GETs and the optimizer's
actual whole-body materializer. Stock controls are duplicated.
Each normal arm makes 2,048 signed reads and 5,120 background
reads. The replay is interleaved, not concurrent; age expiry is
disabled here and separately checked in MA3257.

| Shape / policy | Serving misses | Background misses | Admissions |
| --- | ---: | ---: | ---: |
| Shifted set / stock (both controls) | 370 | 160 | 216 |
| Shifted set / feedback only | 384 | 160 | 227 |
| Shifted set / neutral recency only | 224 | 2,176 | 112 |
| Shifted set / both signals neutral | 216 | 2,176 | 100 |
| Same hot set / all arms | 0 | 0 | 0 |
| Sweep / stock (both controls) | 1,564 | 293 | 298 |
| Sweep / feedback only | 1,564 | 293 | 165 |

Neutral recency cut serving misses on the shifted trace, but
background misses rose 13.6×. Feedback-only avoided 133 copies on
the sweep without additional misses, but did not help the shifted
trace. The mode decision remains workload-specific; do not
default either policy from this deliberately concentrated shard.

All 107,520 normal and 20,160 race reads matched exact bytes. No cache-capacity scaling,
parallel p95 or disk throughput claim. Reproduce with
`bash ma3258/run.sh`; the shorter race replay uses the same
correctness checks, not a timing basis.
