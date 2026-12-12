# MA2146: Native 1 MiB compaction holdout

A different public nginx release drives two ordinary-floor fixtures. Each uses 112 original 32 KiB objects made from repeating source-derived pieces, giving large authentic authority records with known payload. The sparse fixture republishes half its keys six times. The dense fixture republishes one third once, so most victims keep many winners. There are 28 clone/compact/reopen runs in each lane, and every recovery checks all 112 objects, winner offsets, older membership, per-group live bytes and exact compaction reports.

| Bounded read/entry scratch combined | Allocated bytes | Process CPU | Wall time | Copied frames |
| --- | ---: | ---: | ---: | ---: |
| Sparse, 13 groups | 0.358× (7/7) | 0.591× (7/7) | 0.732× (6/7) | 67 |
| Dense, 3 groups | 0.806× (7/7) | 0.852× (6/7) | 0.906× (6/7) | 62 |

Ratios are paired medians; values in parentheses are wins over stock. All arms reclaim the same logical bytes (13,660,205 sparse, 3,152,355 dense). Scratch plus retained frame backing sampled before append falls from 5,283,840 to 3,795,105 bytes on sparse victims but **rises** from 3,170,304 to 3,590,305 on dense victims. Those counters are limited to frame backing and scratch, not measured process peak. A density-aware policy test checks whether the allocation savings can coexist with no such dense backing regression.
