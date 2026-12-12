# LR653: bounded admission is the limit on shared matcher streams
MA2021 extension on the same pinned DF80/DF81 engine and genuine
region graphs. The stream trace records completion order after builds,
not arbitrary rescheduling. Run-offline LRU matches MA2021. A two-hit
online filter skips first references; the next-use simulation admits
only foreseeable reuse and prefers nearer uses during eviction.

| Family | Visits | 16 MiB LRU | 16 MiB two-hit | 16 MiB next-use |
| --- | ---: | ---: | ---: | ---: |
| curl | 121 | 11 | 3 | 31 |
| nginx | 141 | 7 | 7 | 32 |

At 4 MiB the future-informed heuristic found 15 in each; LRU 2 and 1.
Neither heuristic is an optimum for variable-size streams. Two-hit
admission missed the common pattern of only two total visits. A
future-informed result could matter only if the worklist already
exposes specific imminent builds. There is no measured CPU/space gain:
stock insertion and exact collision/drop order are still required.
No default cache recommended.

Native trace generation: MA2014/MA2021 seeded stores, test generator,
`go test -short -run '^TestLR653ReusableAnchorStreamOpportunity$' -v`.
Replay: `python3 replay.py trace.log` and `python3 replay.py --self-test`.
