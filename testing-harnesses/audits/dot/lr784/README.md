# LR784: pack snapshot pages only if cleanup can reclaim churn

[DisCoGC, FAST 2026](https://www.usenix.org/system/files/fast26-bian.pdf)
separates reclaims that move no live data from compaction.
[MINOS, FAST 2027 prepublication](https://www.usenix.org/conference/fast27/presentation/guo)
examines grouping by invalidation time; [MFDedup, FAST 2021](https://www.usenix.org/system/files/fast21-zou.pdf)
illustrates locality across backup versions. Their results are not direct
evidence for ZeroS3's immutable metadata pages.

Reuse LR783's page encoder and real CMake/curl path populations.
Create 12 versions with either scattered or clustered 1% overwrites,
keep three, and charge 4 KiB filesystem units plus a 64-byte pack and
64-byte record overhead. Three pack sizes cross five reclamation policies.
Every pass checks that all retained snapshots' page digests still exist.
The figures omit actual disk latency, open/fsync costs, and metadata files.

CMake, current leaf policy, scattered edits:
- Loose pages: 7.34 MiB retained, 23.47 MiB written.
- Sealed 1 MiB cohorts: 14.85 MiB retained, 15.66 MiB written.
- 128 KiB with compaction at ≤25% live: 6.44 MiB retained,
  17.77 MiB written (1.91 MiB of it compaction).
- 1 MiB compacting at ≤75% live reaches 4.84 MiB retained, but writes
  27.04 MiB. On clustered edits, sealed 1 MiB cohorts retained
  2.90 MiB versus 3.90 MiB loose, without rewrites.

Packing without cleanup is therefore a write/space trade, not a space
win. Repacking makes several lanes promising, but a format proposal needs
real crash publication, exact per-page verification, pack lookup I/O
and staging peak measurements first. No engine change was made.

Run `python3 page-pack-retention.py ../lr783/snapshot-pages.py <cmake.tar.gz> <curl.tar.gz>`.
