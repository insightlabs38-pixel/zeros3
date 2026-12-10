# MA891: signed peer tails were mostly flat, but changing-load medians were not
10,080 exact signed local native reads on measured DF64+MA879. At equal concurrency (one peer stream, one SST stream) compared disabled and bounded SST streak cache. Prepared client signatures before timing and validated normal service status, bytes and range headers. No unrelated route was added.

| Budget / lane | Total CPU | Peer p50 | Peer p95 | SST p95 |
|---|---:|---:|---:|---:|
| 8 MiB, changing SST | .584 | 1.354 | .993 | .473 |
| 8 MiB, cyclic SST | 1.003 | .941 | .869 | 1.050 |
| 16 MiB, changing SST | .519 | 1.000 | 1.033 | .202 |
| 16 MiB, cyclic SST | .775 | .928 | .794 | .895 |
| 96 MiB, changing SST | .538 | 1.117 | .973 | .224 |
| 96 MiB, cyclic SST | .659 | 1.133 | .953 | .952 |

Peer-only p95 ratios were .901/.972/.926, but one real 8 MiB changing measurement made median peer time meaningfully worse even with aggregate CPU lower. Do not promote a default. The two clients are closed-loop, so faster SST changes actual request arrival rate; that is a plausible mechanism, not proof. An independent fixed-offer benchmark must compare service and end-to-end latency plus queue delay without quietly dropping late work.
