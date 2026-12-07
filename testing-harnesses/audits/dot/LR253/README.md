# LR253: smaller raw proof blocks did not reduce remote-page traffic

**Completed, no change selected.** Repacked into the existing cold tier before offload to separate live manifests. Verified real sidecar geometry at 16 or 4 KiB and all 512 byte-checked 4 KiB reads. The endpoint was local, S3-compatible and in process. Each batch began cold, then used the normal 16 KiB remote memory pages.

| Complete tar | Raw proof grid | Sidecar bytes | GETs | GET payload bytes |
|---|---:|---:|---:|---:|
| zlib | 16 KiB | 56,552 | 52 | 1,114,112 |
| zlib | 4 KiB | 59,496 | 52 | 1,114,112 |
| curl | 16 KiB | 154,187 | 95 | 1,851,392 |
| curl | 4 KiB | 154,187 | 95 | 1,851,392 |

Changing only raw proof granularity charges zlib 2,944 B more sidecar space and fetches no fewer remote-page bytes here. It also leaves curl's index and traffic exactly flat. A narrower on-disk proof is not sufficient while the remote path still transfers 16 KiB pages. These are cold-start batch totals, not per-request p95 or Internet latency. The raw log's object_pack_B value comes from the repack's source-pack summary and is not used to judge final offloaded body sizes. The initial co-located-manifest control is separate; it confirms that offload preserves live metadata placement.
