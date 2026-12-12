# MA2026: scoped verification on real retained histories
Pinned DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Actual archived curl/zstd bytes with normal history placement and
offload. Two old versions are promoted using the supported restore
operation, left physically remote, and prewarmed through ordinary
signed ranges. Full deep verification and freshly reopened reads
were exact for all 16 stores, including 20/13 historical roots.

| 2 MiB disk cap | Verify wire stock → scoped | Disk writes | Hot range wire |
| --- | ---: | ---: | ---: |
| curl | 26.43–26.48 → 24.56–24.68 MB | 1590–1593 → 125 | 32,768 → 0 B |
| zstd | 14.63–14.83 → 12.58–12.85 MB | 879–892 → 125 | 32,768 → 0 B |

At 16 MiB both entire fixtures fit; exact wire and writes unchanged.
The independent normal whole GET after verification still filled
and evicted when needed (4–5 curl and 1 zstd evictions in the scoped
overflow lanes). No process-wide remote policy and no validation
check removed. This scopes ordinary pack verification only; a CLI
default would also need auxiliary/representation coverage.

Replay with MA2023 diagnostic patch, LR642 fixture helper, LR631
archives and `LR642_EXT4`; run TestMA2026ScopedVerifyOnReleaseHistories.
