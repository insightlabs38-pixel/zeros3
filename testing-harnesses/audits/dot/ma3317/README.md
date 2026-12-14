# MA3317: Right-size signed DF99 replication scratch

Three ordinary paired rounds of real signed replication,
37 source exports and 37 exact published destination versions
per case, two batched imports each. A fourth and fifth lane
separate block sizing from pool borrowing and provide stock
repeat controls. All transfer counters and object bytes match.

The temporary decoded signing buffers allocated a combined
2,097,152 B unconditionally in stock. Right-sizing requests
used 249,462–255,115 B without changing the frame size. Median
whole-pass cumulative allocation went from 80.35 MB (stock
start) / 80.17 MB (stock end) to 78.37 MB with sizing alone.
No reliable wall-time win. The pooled spool-only median was
80.20 MB; don't take a shared-pool change from this result.

Ordinary and race passed signed exact replay, incumbent
equivalence, partial failure, lost reply and mixed partition.
[MA3325](../ma3325/PLAN.md) checks exact one/multiframe edges
and qualifies the one-line signing allocation separately.

[Normal](raw/focus.log) · [Race](raw/race.log)
