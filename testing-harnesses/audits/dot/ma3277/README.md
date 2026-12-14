# MA3277: Compact adjacency helps even when base declarations exist

The fixture prices an ordered dependency graph, not an entire proof
pass. The lab arena uses 32-bit row links; appending edges in input
order makes each reverse link visit dependents in the stock stack
insertion order. Duplicate edges can be recognized at their head for
the current dependent. Optional selective hashing indexes only
declared base digests, still mapping each to its first live job.

| 262,144 jobs | Stock A / compact full index / selective / stock A, allocated MB |
| --- | ---: |
| Sparse dependencies | 35.94 / 25.21 / 4.38 / 35.94 |
| One widely shared base | 57.06 / 40.98 / 19.99 / 57.06 |
| Layered graph | 38.56 / 35.75 / 35.75 / 38.56 |
| Declared base not live | 35.93 / 25.19 / 4.19 / 35.93 |
| Mixed dependencies | 46.19 / 41.95 / 42.04 / 46.19 |

Both lanes matched 360 exact orders, including cycles, duplicate
job digests, repeated bases, missing bases, nil records and the
owner's multi-base reference. At high density the full arena cut
mixed allocation count from about 400k to about 1k; mixed medians
were ~141 ms full vs ~190 ms selective and ~206/~228 ms stock.
Selective's ~23 ms sparse was stronger than full (~55 ms) and
both stock medians (~70 ms). Holds are synthetic graph inputs and
small repetitions, so no default. [MA3283](../ma3283/PLAN.md)
tests a capped automatic selection and actual live-edge reservation.
