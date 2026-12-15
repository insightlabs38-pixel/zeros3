# MA3327: Stream the captured history view during prune planning

The existing namespace merge already emits live keys in lexical
order. Keep only selected groups while scanning, reserve the final
plan once, and discard all provisional counts on a read error.
A single-key plan still takes the incumbent path. The chosen
history pointers remain immutable under a real concurrent writer.

A published checkpoint plus 24 later overwrites supplied 384 keys
and 1,560 retained rows. Three ordinary alternating rounds:

| Selection | Count | Stock allocated | Streaming allocated |
|---|---:|---:|---:|
| None | 0 | 583,256 B | 508,440 B |
| Sparse | 24 | 586,712 B | 514,808 B |
| Dense | 1,560 | 796,248 B | 773,304 B |
| Age plus keep-last | 1,176 | 747,128 B | 724,184 B |

Sparse median planning time was 381/390 µs for both stock
controls versus 290 µs. Point and missing-bucket controls stayed
exact. All six full results match, including internal selected
IDs, order and counters. A post-capture archive stays out of the
old plan and appears in the next plan. No default from this
single native shape, and no claim about apply/checkpoint latency.

[Normal](raw/focus.log) · [Race](raw/race.log)
