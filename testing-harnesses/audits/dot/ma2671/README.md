# MA2671: full dispatcher and real-path sparse projection holdout

Rebase MA2666's candidate onto the DF89/DF90 owner pin. Use CMake's
authentic sorted paths and compare the exact stock dispatcher, banked
candidate, and a conservative tiny-only gate. SHA roots, root replies,
both branch widths and both hint widths matched at every tested scale.
Two focused and two race groups passed, including signed replication.
The separate old-peer executable case was skipped. No engine default selected here.

Five-run allocation medians, bytes per cold build:

| Paths | Stock | Banked | Tiny-only |
|---|---:|---:|---:|
| 12 | 2,243,833 | 29,016 | 29,016 |
| 512 | 2,581,240 | 767,952 | 767,952 |
| 2,048 | 3,595,080 | 2,411,120 | 3,595,160 |
| 4,096 | 4,956,968 | 6,363,888 | 4,957,048 |

The dispatcher had effectively identical allocation counts; mixed warm
medians varied by scope (banked 4–16% slower in six of seven lanes,
and 8% faster at 4,096 paths). This is a microbenchmark, not
signed request latency. Tiny-only avoids large build overhead but drops
useful medium-case savings. At 4,096 paths, 3,974 distinct leaves fill
2,600 banks: the old predictor starts sparse and then promotes while
building. MA2674 tests choosing from actual bank occupancy before writes.

Source pin is the integrated owner engine
`fdb3c553890488ad1c9da2f38c94a96513e60944`. The launcher derives the banked
candidate from MA2666; test source and raw Go receipts are included.
