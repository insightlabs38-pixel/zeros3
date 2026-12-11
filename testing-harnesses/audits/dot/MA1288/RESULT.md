# MA1288: a cooperative yield does not protect the foreground

Same co-located peer test as MA1283. Compare late, ordinary overlap,
and overlap that calls `runtime.Gosched` after approximately every
256 KiB of snapshot reads. Six interleaved triples per lane with
7,200 exact foreground ranges and 36 exact post-offload ranges.

| Lane | Offload median ms: late / overlap / cooperative | First 50 ms service p95 | First 50 ms scheduled p95 |
|---|---:|---:|---:|
| Undelayed 15 MiB | 97.91 / 69.07 / 69.51 | 0.412 / 0.291 / 1.426 ms | 1.895 / 2.733 / 5.383 ms |
| +3 ms per origin request | 110.35 / 77.88 / 79.82 | 0.383 / 0.782 / 0.689 ms | 1.637 / 2.826 / 1.518 ms |

Cooperation preserved over half of the offload gain, but exceeded the
predeclared 10% foreground allowance for undelayed service and scheduled
latency, and delayed service latency. The 200 ms lane included
post-completion samples and some large scheduling outliers. Reported
figures are the medians of six within-arm p95s, with pooled/worst-case
values and per-pair comparisons in the raw summary. The instrumentation
did not establish a single cause of the tail behavior.

Reject this simple yield policy. Keep the synchronous path separate.
If further overlap is investigated, measure explicit traffic admission
or isolated resource capacity rather than tuning a Go yield interval.
