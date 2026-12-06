# LR128: Faster seal proofs do not guarantee faster PUTs
**No engine change.** Comparing MA191 against MA192+MA193 on native
local Store requests, the two patches retained their seal allocation
savings on ext4. They did not produce a general concurrent service
latency gain. Dense tiny-object traffic benefited in allocation; that
did not reliably move clock time on this host.

## Isolated ext4 segment seals
P2, 12 samples per engine, forward then reverse order. Every sample
produced the same independently verified pack digest at its row count.

| 32,768 raw rows | MA191 | MA192 | MA193 |
|---|---:|---:|---:|
| Seal allocation, MiB | 10.41 | 7.19 | 3.44 |
| Median seal, ms | 31.34 | 27.79 | 21.24 |

At 4,096 rows, 2.37→2.00→1.53 MiB; elapsed medians were
6.26→7.19→6.10 ms. These are read-after-write results, not remote reads.

## Full local Store traffic
Four writers, zero or two fixed-paced readers, and every acknowledged
body checked after additional deep pack verification. No HTTP/signing
or network overhead. Two labels per build measure order and device drift.

- Dense 1 KiB objects with two rolls and two readers on P4 used
  52.8–53.7 MiB across baseline labels and 50.6–50.8 MiB after the
  patches. The no-reader control also allocated less.
- 64 KiB objects had similar allocation across engines. In the first
  P4 six-roll lane, the patch was slower; in the P2 lanes, same-engine
  repetitions sometimes varied more than the patch effect. A six-roll
  workload here is not the same as one 32,768-row seal.
- In the reversed-order six-roll check the direction flipped. The
  no-roll control also drifted. That second panel overlapped another
  audit on the same ext4 volume, so it is a contention sensitivity,
  not an isolated replication. No general throughput or p99 claim.
[Sources](SOURCES.md) · [Reproduce](REPRODUCE.md). tmpfs and ext4
receipts are labeled separately; the temporary-mount clarification is
recorded in the campaign history.
