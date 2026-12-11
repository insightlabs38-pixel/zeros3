# MA1592: reuse verified stream-task metadata within a response

DF73/74. A task is recycled only after the ordered consumer has
finished its chunk bytes and closed its pack-run reader. The next
task reuses digest/locator staging, with a fresh completion channel.
No shared/global pool, body reuse, verification change, or relaxed
task/in-flight limits. Both arms return exact signed whole/interior
responses, verified by byte count, status and an independent body
SHA. 80 responses on real curl/nginx local warm packs.

| Run cap | Reuses per four requests | Allocation counts stock -> reuse | Paired CPU ratios |
|---|---:|---:|---|
| 1 MiB stock | 2 | 2,066 -> 2,068 | .924 / 1.030 / 1.071 / .963 / .391 |
| 32 KiB laboratory split | 206 | 6,741 -> 6,195 | .744 / .958 / .879 / .923 / .906 |

Short-run count reduction repeats in every pair; allocation bytes are
less conclusive because buffer pool churn moves large slabs between
pairs. The stock outlier does not make the change a normal-path
speedup. Confirm with real fragmented objects at the stock cap
before considering a patch. Do not change the default run size.
