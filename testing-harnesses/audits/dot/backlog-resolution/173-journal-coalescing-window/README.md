# 173: Bounded journal group coalescing

Independent experiment on DF139 engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c, not cumulative. Test-only leader delay of 100/300 microseconds before a lone group drain, preserving native journal commit and synchronization; comparison against immediate drain. Real ext4, 1/2/4 paced writers, two rotations, 128 PUTs per writer per lane. All 18 runs validated acknowledged content and deep reopen.

| Writers | Immediate groups (two runs) | 100us groups | 300us groups |
| --- | ---: | ---: | ---: |
| 1 |128/128|128/128|128/128|
| 2 |256/256|128/129|251/132|
| 4 |283/301|221/205|168/162|

The higher concurrency case reduces durable group count substantially, but the two-writer case is inconsistent at 300us and wall/p50/p99 are highly variable. For example 4 writers at 300us improved first rotation wall 1084→487ms but regressed second 364→526ms. Single-writer group counts cannot improve and the second rotation immediate p50 is 1.38ms versus 2.50/2.69ms. Host interference is visible in CPU and tail measurements. Held: do not impose an unconditional coalescing delay. Revisit only with a naturally pending cohort and a tighter latency predictor, across stable paced and bursty cases. Preserve all native sync and acknowledgement semantics. Experimental diff and exact raw observations retained; no accepted production patch.
