# MA1042: exact suppression of redundant anchor attempts

On top of MA1038. Because the table is insert-only, after p.Slots attempts for identical full hash, future attempts at that same home and tag must fail: either the tag budget is exhausted or the probed range is already full. Keep original accepted table and ordering. Consecutive and 16-entry recent variants matched every tested table at three windows and slot budgets.

- 32 MiB uniform input with a selected repeated anchor: allocated 208.3→19.9 MB; same four anchors. A few isolated nonuniform bytes raised the accepted count to 102 but retained the same memory reduction. Three-run medians were ~85 and 73 ms for consecutive versus unchanged ~272–337 and 268–292 ms.
- Periodic input benefited only from the larger recent table, but this made unrelated random ~33% slower. The consecutive version was ~8% slower on random with no memory gain, so do not enable either unconditionally.
- Follow-up: direct exact uniform fast lane plus a density-triggered consecutive mode, to protect repetitive data without a large normal-input regression. Keep candidate count/slot policy unchanged; a sampler that simply discards excess anchors is not equivalent.
