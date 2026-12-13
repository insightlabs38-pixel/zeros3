# LR785: page packs need scoped reads, not whole-pack verification

Extend LR784's retained-page model with byte offsets. Keep each page's
own digest/proof; calculate exact adjacent spans and optional 4/16 KiB
gap bridging. Compare an oldest retained snapshot, newest snapshot, and
the union of all three retained snapshots. No real filesystem timing or
I/O was measured here. Page contents and size accounting are LR783/784.

CMake, current leaf size, scattered edits, newest-snapshot scan:
- Loose: 475 files and 475 reads, 1.00× needed bytes.
- 128 KiB packs with 25%-live compaction: 54 files and 182 exact spans,
  1.012× needed bytes including record overhead. Reading the whole
  touched packs instead would use 2.60× the needed bytes.
- 1 MiB packs: 11 files and 170 exact spans. For the retained union,
  12 files/132 spans replaces 923 separate page files.

At 128 KiB with clustered edits, the newest scan has 32 files/38 spans,
and whole packs cost only 1.17×. Read policy must therefore depend on the
layout and the requested roots; fewer files do not imply that whole-pack
I/O is always cheaper. A realistic next prototype should verify each
requested SHA independently, then benchmark range reads, writer fsync,
pack index recovery, and GC in one lifecycle. No engine changes.

Run `python3 page-pack-scan.py ../lr783/snapshot-pages.py ../lr784/page-pack-retention.py <cmake.tar.gz> <curl.tar.gz>`.
