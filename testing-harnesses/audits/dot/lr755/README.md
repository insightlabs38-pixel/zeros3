# LR755: exact association costs for directory-sync source holders

DF86 scans the live window from its first file to find every
missing digest's source. Price compact uint16 holder lists
against a fixed dense mask on actual per-file CDC digests from
pinned CMake and curl release pairs at 32/128/1,000-file batches.
Real path ordering and a paired-path cohort are separate. A
deterministic mask of missing file candidates controls when the
first holder is not suitable, without injecting filesystem races.

Match holder order with the old scan for every shared digest and
a stable subset of unique ones. Report probe counts and raw typed
array sizes, excluding the digest map and full directory roster.
This is a planning screen, not a signed-transfer test or a patch
to the active DF88 owner branch.

The graph-structure analog is static adjacency rather than a
dynamic graph store. [BACH, PVLDB 2025](https://www.vldb.org/pvldb/vol18/p1509-miao.pdf)
makes explicit why packed sequential rows fit scan-heavy work
but not in-place updates. A directory window's holder associations
are immutable; a separate liveness mask changes. [ACGraph](https://arxiv.org/abs/2511.07886)
also motivates examining the small-neighborhood case separately.
Both papers concern different I/O systems; their speedups do not
transfer to signed sync.

All 36 release/window/drop lanes passed. For adjacent CMake at
width 1,000: 22,874,580 modeled sequential probes versus 46,057
indexed in the healthy lane, with about 297 KB CSR tables summed
over 58 windows versus 5.88 MB dense masks. Paired CMake at
width 32 was the small dense exception (225 KB bitsets vs 232 KB
CSR per complete trace). Actual signed upload time, per-window
heap and owner error attribution still require separate measurement.
