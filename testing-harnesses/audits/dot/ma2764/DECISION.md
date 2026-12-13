# Reuse seal input storage across one reload

agReloadLocked visits multiple groups serially. agReadSeal copies
digests and scalars out of its CRC-checked payload, so no returned
entry points into the raw read buffer. Reuse only this raw byte
buffer, at most 512 KiB, and only during one reload. Retention beyond
the reload, fallback scan buffers, verifying an individual seal, and
writes are not changed. Independently assess the MA2759 capacity
hint and test the two combined for allocation and CPU overlap.

Use the same exact winner/tomb/file counters as MA2759; add default
1 MiB groups backed by 56K records. Require exact reopened records
and group bytes. Show paired throughput but select from allocation
reductions only if there is no repeated CPU/elapsed loss.
