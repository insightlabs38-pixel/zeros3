# LR150: Pack existing authenticated snapshot pages and reclaim dead blocks

**PROMISING at 256 KiB with aligned discard.** MA230 found a
capacity penalty from changing old page cut identities. Here the
actual ZMP1 page bytes and roots never change: pack by first-observed
snapshot epoch, retain a checksummed full-digest directory, and
point native traversal at exact ReadAt ranges. No codec or new
engine format is selected. Four [primary sources](SOURCES.md).

189 physical cells per pass: five histories, loose baseline, 64/256
KiB slabs and three expiry strategies. Dir entries are included in
physical allocation. Reopen indexes and run native full SHA/row
checks after every prefix expiry. Counts and raw read bytes match
the original tree in every cell. No external data or real buckets.

| Last retained root | Loose | 256 KiB + discard | File count |
|---|---:|---:|---:|
| Git-tree holdout | 761,856 B | 520,192 B (-31.7%) | 93 to 4 |
| Variable-row holdout | 1,814,528 B | 1,290,240 B (-28.9%) | 202 to 6 |
| Stable | 897,024 B | 569,344 B (-36.5%) | 109 to 3 |

At Git expiry, keeping partially dead slabs used 569,344 B, discarding
interior blocks reached 520,192 B with no survivor rewrite, and 50%
compaction reached 536,576 B while rewriting 9,730 B. The wide
256 KiB compaction arm wrote 257,100 B yet finished above discard.
Requested hole bytes can double-count repeated operations; physical
observed blocks are the result. No filesystem/NAND rewrite inference.

Confirm compaction reads and hashes surviving bytes from the old
physical pack before rewrite, not from its in-memory fixture. Timing
receipts are exploratory, with fresh opens per page. Concurrent
readers, digest resurrection, activation, staged migration peak and
live engine CAS GC are not qualified. MA231 is the bounded cutover
experiment, not an engine default.
