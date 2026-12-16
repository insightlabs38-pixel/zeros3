# MA4254: the one-window carry buys CPU at a measurable memory price

The one-stamp candidate and original reader open the same frozen,
producer-verified numeric archive records presented as current.
Both families replay exact signed bytes through an in-process
handler with cache settings fixed within each pair. Three rotated
arm pairs per cell, independent first-write holds, and race replay.

For 512 KiB batches, median process CPU falls 9.4–32.1% across the
12 family/cache/concurrency cells and allocated bytes fall 17.2–20.9%.
Ten CPU cells win all three pairs; the other two win two of three.
Elapsed medians range from 24.0% faster to 9.4% slower. Small
4/128 KiB lanes show flat allocation and mixed CPU/time. Whole
object CPU does not uniformly improve.

The first-write hold quantifies the cost: one verified window adds
about 256 KiB of live heap per body, approximately 8 MiB at 32
concurrent bodies. With verified reuse on, the 32-body lane moves
from ~9 MB live-heap delta to ~17.6 MB. Hold timing is not throughput.
The patch passes signed normal/race and exact forward/inverse plus
both Linux builds, but is **not a default**. [MA4268](../ma4268/PLAN.md)
keeps only the unserved suffix or declines a costly carry.
No media/network speed or production p95 claim follows.
