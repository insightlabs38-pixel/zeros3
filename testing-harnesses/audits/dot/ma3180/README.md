# MA3180 · Native curl replay: real reuse, costed by the request

All 20 materializations returned the same 26.04 MB archived body.
Each arm kept the same serving-cache no-fill behavior. Stored bytes
below are local checked packed record payload, not wire traffic or
physical disk I/O; high water is request-local retained payload.

| Arm | Checked reads | Payload read | Cumulative Go allocation | High water |
|---|---:|---:|---:|---:|
| 8 MiB control | 478–479 | 63.38–63.43 MB | about 94.9 MB | 8.39 MB |
| 12 MiB | 367 | 47.03 MB | about 78.0 MB | 12.58 MB |
| 16 MiB | 292 | 36.10 MB | about 66.6 MB | 16.78 MB |

In all five pairs both larger caps reduced allocation and CPU against
both stock arms. Median CPU versus the same-stock control was
0.731× at 12 MiB and 0.691× at 16 MiB. The control had a large timing
outlier against stock in one round; read and allocation counts stayed
stable. This is one warm native corpus, not an RSS or broad throughput
claim. The 12 MiB choice uses 4 MiB less live payload than 16 MiB;
keep defaults until [MA3182](../ma3182/PLAN.md) checks distinct archive
behavior and actual two-reader overlap.
