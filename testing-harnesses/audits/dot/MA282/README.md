# MA282: when native segment ingest actually produces wide groups

**REVIEWED_NO_FINDING for further policy change.** MA281 made the group lookup allocation independent of group width. This follow-up measures *when* that matters without treating a known-record microbenchmark as cold-ingest or request throughput evidence.

| Native ext4 ingest, 512 distinct object names per cell | 1, 8 or 32 clients | 128 clients |
|---|---:|---:|
| Cells across P=1,2,4 with two repeats | 108 | 36 |
| Candidates in groups with >64 records | 0/83,799 across 28,051 groups | 17.29–99.80% across cells, median 80.78% |
| Same share with distinct bodies at 128 clients | — | 24.80–99.80% |
| Same share with eight cycling bodies at 128 clients | — | 17.29–94.69% |
| Largest group seen | 62 | 254 |

Each cell starts with a fresh local store, with payload size 64 B, 4 KiB or 64 KiB. Native stream ingestion and manifest commits run concurrently; every object digest is checked and every commit must return success. A digest repeated across candidates is not necessarily a packed hit on the captured snapshot. Candidate weights can include both content and manifest records; no signed HTTP, comparison of working throughput, device diversification or production traffic trace. Observational mutex/CPU quotas can shift grouping, so report the replicated ranges rather than one typical fraction.

The >64 cohort is real at 128 concurrent clients on this machine, but absent in the smaller tested cohorts. MA281's 1,024-known-record condition remains a stress panel, not directly realized here. No new production delta. If ingest profiling later puts this path on the critical path, match signed concurrent traffic and distinguish new, snapshot-present and same-group duplicate records before selecting further optimizations.

[Repeat the experiment](REPRODUCE.md) · [Per-cell summary](raw/summary.tsv).
