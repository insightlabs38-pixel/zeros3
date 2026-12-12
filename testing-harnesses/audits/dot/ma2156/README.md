# MA2156: Native durable writer holdout for one-buffer framing

Complete grouped journal files (including seal/trailer writes, if present) SHA-match the incumbent in 70 fresh scratch trials on a different zstd source. Every reopened object matches. Pairs rotate and retain the real sync path; the sync wrapper records count and elapsed time per arm. These are whole authority publications, not the isolated framing loop.

| Pin pieces | Publications per arm | Allocated bytes | CPU | Wall | Stock wall in group sync |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 64 | 0.974× | 1.050× | 1.074× | 83% |
| 64 | 64 | 0.900× | 1.033× | 0.998× | 71% |
| 1,024 | 12 | 0.859× | 0.949× | 0.929× | 26% |
| 4,096 | 12 | 0.848× | 0.950× | 0.947× | 13% |

Allocation wins all seven pairs on each pin lane; CPU/wall are mixed and sync counts match. The native representation stayed on the original framing with flat allocations and mixed timing. Choose a guarded candidate for grouped records with at least 64 typed pieces on observed allocation, not a latency claim. Preserve the default path for tiny, legacy and representation records. MA2151 is substantially faster in isolation but does not establish a durable write speedup.
