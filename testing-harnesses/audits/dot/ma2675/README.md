# MA2675: actual packed reads of retained snapshot pages

Scratch-only prototype for LR784/LR785, not a proposed ZeroS3 format.
Extract the exact DF89/DF90 page encoder, generate 12 snapshots from
CMake/curl release paths and sizes with three retained roots, and compare
loose files, sealed 128 KiB packs, and packs compacted at 25% live.
Pages reused during writing are reread and checked. Final reopen rebuilds
the offset index and verifies every requested page against its digest.

CMake with scattered 1% changes:
- Loose: 7.68 MB allocated, 24.46 MB written.
- Sealed without compaction: 10.53 MB allocated, 16.47 MB written.
- 25%-live compaction: 6.57 MB allocated, 18.53 MB written.
- Latest-snapshot verification: 53 opens and 188 positional reads
  instead of 475 opens/reads; actual bytes were 2.56 versus 2.55 MB.
- File sync calls: 150 instead of 2,920. This does not count directory
  syncs or measure latency.

Clustered CMake updates kept 3.01 versus 4.08 MB with compaction,
and the latest snapshot used 32 opens and 33 reads. Every one of the 24
rows verifies all needed digests; the fixture includes authentic paths
but controlled synthetic metadata changes. These are ext4 data blocks,
not general production figures. The scratch rewrite/reopen exercise
does not establish crash recovery or deployment viability.

Run `run.sh` with the fixture layout, or extract the pinned metadata
writer using MA2670's script, rename its `main` to a support function,
and run it with `packed_pages.go` and the two release tarballs.
Owner pin `fdb3c553890488ad1c9da2f38c94a96513e60944`. No production changes.
