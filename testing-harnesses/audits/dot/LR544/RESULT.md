# LR544 | Bound discardable pack extents before proposing a format

[ByteStore DisCoGC, FAST '26](https://www.usenix.org/system/files/fast26-bian.pdf), §§2–4, avoids carrying live bytes when a log-file range is provably dead and aligned to its discard unit. Transfer question: how much dead space in ZeroS3 actually falls in complete, contiguous aligned spans once version retention and content sharing are resolved?

Pinned DF77/78. Three generated histories of valid objects with sealed packs and real history prune/reopen. Validate every pack first and use the engine's exact reachability set. Protect every copy of a live digest and every nonraw record conservatively. Keep pack headers, footer and terminal index outside candidate spans. Count full aligned units within adjacent dead-record extents of mixed packs only; 48 independent signed survivor ranges matched.

| Layout | Dead raw record bytes in mixed packs | 4 KiB aligned | 16 KiB aligned | 64 KiB aligned |
|---|---:|---:|---:|---:|
| Interleaved | 1,903,192 | 1,839,104 | 1,654,784 | 983,040 |
| Clustered | 1,968,768 | 1,949,696 | 1,900,544 | 1,769,472 |
| Shared bodies | 10,444 | 0 | 0 | 0 |

The geometry can be worthwhile without strong sharing, but the body-sharing control leaves no discardable aligned range. At 64 KiB, clustering captures 90% of listed dead records versus 52% interleaved. These are byte-position opportunities, not physical reclamation receipts. No pack was altered. Current pack identity covers these bytes; zeroing or punching a current pack would break verification. Any future format would need a proven authenticated replacement mapping and physical gains after costing its metadata. Do not implement it from this generated panel alone.
