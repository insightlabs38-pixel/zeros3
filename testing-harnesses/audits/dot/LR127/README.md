# LR127: Durable staging shrinks the pack count, not necessarily the work
**No engine change.** Buffering cohort tails even with an ideal compressed
staging file cut the combined count of staged and sealed file-epochs. It
also mixed expiration times in the same immutable pack, increasing the
amount of surviving content copied at reclaim. Native uncompressed
staging carries an additional size/recoding penalty.

Primary lane: 512 KiB, mixed collection at 50% dead. Ratios against
immediate compressed cohort placement, across eight generated histories
from four verified release pairs. File-epochs include every retained
open staging file.

| Placement | Total writes | File-epochs | Physical byte-epochs |
|---|---:|---:|---:|
| Ideal compressed, carry ≤ 2 ticks | 1.19–1.25× | 0.49–0.66× | 1.01–1.03× |
| Ideal absolute-expiry bins, width 2, carry ≤ 2 | 1.12–1.26× | 0.68–0.85× | 1.00–1.02× |
| Native raw framing, in-place carry ≤ 2 | 3.55–5.67× | 0.90–1.76× | 3.30–5.40× |
| Persist raw tails, then recode, carry ≤ 2 | 3.43–4.80× | 0.49–0.66× | 1.19–1.69× |
| Ideal carry ≤ 1 + GC grace ≤ 2 | 1.00–1.01× | 0.66–0.77× | 1.04–1.12× |

One gain does not imply another. Strict calendar width 1 under the
four-lane cap was the same as immediate placement. Grace alone with no
stage reduced rewrite bytes 4–31% at 0–4% extra byte-epochs without
reducing file-epochs. Grace is a model using declared expiry, not a
new GC default. The only optimistic primary combination meeting
≤5% extra writes, ≥20% fewer files, and ≤3% extra byte-epochs did so in
one of eight histories, and still assumes compressed stage writes.

The engine audit verified existing raw seal semantics separately:
152,161 durable bytes in the same inode, 12 records, **688 bytes appended**
for the index and footer, and six exact native whole-body reads in both
views. No new cohort-aware staging, untested compression on the write
lock, or crash/barrier changes are part of this result.

All 1,600 final cells verify liveness at every tick. Fixed, calendar,
and grace builds have identical common ledgers. Generated retention and
file counts are not production observations, queue time, RTT, or prices.
[Sources](SOURCES.md) · [Reproduce](REPRODUCE.md).
