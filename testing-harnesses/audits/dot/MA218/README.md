# MA218: Segmenting the disk-cache victim can trade local writes for remote reads

**PROMISING under tight caps on large objects; no default change.**
Scope an immutable remote object's disposable cache to inline-tagged
subfiles so a cache fill can evict older parts of that same object.
No pack/remote format changes. CRC still binds the global page index;
segment directories preserve the original object-generation identity.

| Native authenticated loopback | Whole file → 64 pages GETs | Remote bytes | Disk writes |
|---|---:|---:|---:|
| Main cohort, 4 MiB | 356 → 294 | 49.45 → 30.05 MB | 253 → 914 |
| Main cohort, 12 MiB | 306 → 291 | 30.79 → 29.55 MB | 765 → 883 |
| Toolchain holdout, 4 MiB | 380 → 291 | 56.19 → 29.52 MB | 253 → 885 |

At 4 MiB, 256-page and 512-page scopes used 32.20 and 36.33 MB on
the main cohort. Peak file count and cold writes are not inferred from
GETs. The 64-page variant ended at five files and 3.69 MB physically
charged; whole-file retained one file and 4.18 MB. At 12 MiB the three
variants had identical fetched-byte totals in the main cohort.
Exact signed range contents were checked for all 348 calls per case.

Independent reuse of LR82's physical page-demand provenance: 16
ext4 replay cases, three cold/reopen/reverse phases, 217,200 checks
including explicit misses. The 4 MiB one-key first pass reduced page
miss bytes 76.48 → 31.29 MB but increased successful local slot writes
250 → 1,910. The 19-key held-out first pass reversed direction
51.93 → 54.18 MB and wrote 2,973 → 3,317. These are disk demand
bytes, not actual S3 transfer. Four open handles, physical budgets,
short/torn reads, generation separation and exact refill were verified
under the race detector. Pinned restart, eviction and range tests ran
under race for all four geometries.

Isolation is only useful where an oversized indivisible object is
actually pinning capacity. Production requires more held-out access
traces, an explicit write budget, and review of older cache namespaces
and descriptors during upgrade. No real S3/device endurance claims.

Twelve normal native offload cells: 4,176 signed range checks;
the 12 MiB holdout reduced transfer 30.77 → 29.36 MB and wrote
765 → 875 slots. An additional full six-object race run on the
holdout exceeded an 85 s timebox; it is not counted as a pass.
The smaller targeted race gates above completed. Zero-fuzz patch
reapplication reconstructed the tested source exactly.
