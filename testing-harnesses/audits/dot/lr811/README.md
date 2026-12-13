# LR811: older group membership needs a set, not repeated sequence IDs

36 real grouped append/reopen/compaction traces over 384 keys and
24 generations. An independent disk scan reconstructed the same
older-group set for every key, with 5,592,320 hosted finite checks
of the membership predicate. Every winner, retirement, and final
group report/file digest matched within each workload.

| Write order | Sequence entries, old → coalesced | Older-slice backing capacity |
|---|---:|---:|
| key-local bursts | 8,887 → 437 | 98.3 KB → 3.50 KB |
| four-generation stripes | 8,887 → 2,343 | 98.3 KB → 24.6 KB |
| separated generation waves | unchanged | unchanged |

Capacity results held again after rebuilding the log on reopen.
Compaction time improved in all six burst pairs, but append CPU
and timing were mixed, so this is a retained metadata improvement,
not a general ingestion gain. No change to on-disk frames or to
the proof for discarding tombs. See SOURCES.md for the visibility,
buffer-footprint and log-GC research that motivated the comparison.
