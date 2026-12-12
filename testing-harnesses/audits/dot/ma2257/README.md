# MA2257: Exact bottom-k shortcut on complete zero tiles
In the validated unchanged-buffer stream, tile window starts in runs of 4096.
Test each tile plus its 15-byte lookahead against zero. A completely zero tile
contains only one distinct 16-byte hash, so add it once; other tiles retain
each original window, even across tile/read boundaries. The separate
32-byte sampled fingerprints and all source bytes/checksums remain unchanged.

| Two files per lane | Standalone CPU | Combined CPU | Standalone / combined windows avoided |
|--|--:|--:|--:|
| nginx TAR | 1.005× | 0.989× | 0 / 0 |
| zstd TAR | 0.976× | 0.921× | 376,709 / 376,739 |
| curl TAR | 0.986× | 0.989× | 0 / 0 |
| native git and Go ELFs | 1.012× | 1.001× | 0 / 0 |
| sparse file controls | 0.395× | 0.517× | 21,031,440 / 24,901,665 |

Five paired measurements per lane and path; all 100 output metadata hashes
exact. The sparse exercise used legitimate sparse files with generated layout;
it is not a production traffic estimate. Raw ELF versions are identified by
input SHA-256. Ordinary release and ELF results are near flat, and pool
allocation variability is not credited. Physical storage and source I/O
were not changed. MA2262 tests actual native index builds on real SQLite files
with zero-heavy and populated contents before selecting any change.

The two raw receipts are split because adding non-TAR lanes initially reached
the TAR precondition; only those blocked lanes were then run. The release and
short-read evidence was preserved without a rerun.
