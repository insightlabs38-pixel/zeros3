# MA2287: warm DEFLATE holdout across release archives
Pinned DF82/83 engine `649a7525`, Go 1.27 linux/amd64. The MA2283 switch changes only the time at which the ordinary writer is allocated. Run an identical warm-up pack immediately before each timed pack, then compare two independent stock labels and the candidate in rotated order. Each of four lanes had 12 pairs (144 measured packs plus warm-ups). Whole pack hashes and all codec counts matched within each lane.

| Release TAR | Lane | Median allocated bytes vs two controls | Median process CPU vs two controls | CPU wins out of 12 |
|---|---|---:|---:|---:|
| nginx 1.28.3 | 32 cold native | 1.000 / 1.000 | .968 / 1.032 | 7 / 6 |
| curl 8.17.0 | 32 cold native | 1.000 / 1.000 | 1.030 / 1.054 | 5 / 4 |
| nginx 1.28.3 | JSON preset + ordinary | .896 / .895 | 1.043 / 1.091 | 4 / 4 |
| curl 8.17.0 | JSON preset + ordinary | .898 / .898 | 1.002 / .965 | 6 / 8 |

The colder path retains its size check and did not reproduce the original 17–29% slowdown, but nginx mixed shows a real CPU tradeoff to check in a sustained pipeline before any recommendation. Do not describe the allocation results as RSS or end-to-end latency. Replay with `bash ma2287/run.sh` from the audit harness root.
