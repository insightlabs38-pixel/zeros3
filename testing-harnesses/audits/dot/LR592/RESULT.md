# LR592: ext4 projection of loose-chunk directory depth

Test-only filesystem projection, not native ingest. Three serial repeats rotate 0, 8, and 16 digest-prefix bits in directory paths. Identical SHA-256-shaped names and exact 32-byte payloads are staged in private ext4 fixtures. 87.5% expire, then 12.5% new unique names arrive; no directories are removed. The scan opens and stats every directory and counts each file, but does not stat files. Lookups are warmed first by a complete exact-byte verification; five repeats per fixture. Directory st_blocks excludes data blocks and inodes.

| Initially written | Prefix bits | Directory bytes after expiry | After fresh writes | After-expiry scan |
|---:|---:|---:|---:|---:|
| 4,096 | 0 | 425,984 | 425,984 | 0.20 ms |
| 4,096 | 8 | 1,052,672 | 1,052,672 | 1.21 ms |
| 4,096 | 16, current topology | 17,272,832 | 19,202,048 | 22.15 ms |
| 16,384 | 0 | 1,736,704 | 1,736,704 | 0.85 ms |
| 16,384 | 8 | 2,772,992 | 2,772,992 | 2.00 ms |
| 16,384 | 16, current topology | 60,416,000 | 66,871,296 | 82.36 ms |

On the larger case, single-level 8-bit sharding used 95.4% fewer post-expiry directory blocks. Median warmed lookup of 1,024 selected surviving files was 4.36 ms vs 5.31 ms; this small difference is not proof of a cold-read or concurrent-writer benefit. Even the flat directory retained blocks after expiry. Reads and all surviving payloads verified in all 18 fixtures. Physical values are filesystem- and mount-dependent.

[CoFS, FAST '26](https://www.usenix.org/conference/fast26/presentation/wang-li) and [RubikFS, FAST '26](https://www.usenix.org/conference/fast26/presentation/huang) motivate eliminating metadata traversal, but their immutable images do not solve directory publication or live migration. No proposed layout change yet. Test across concurrent creation/fsync, larger active sets, packs, and restart/compatibility before recommending a new format.

Reproduce with `python3 shard_layout.py /path/to/ext4/scratch`. Timings exclude fsync; separate native LR591/MA1778 measured actual GC/reingest.
