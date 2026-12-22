# 060: Typed volume dirty-table metadata study (F46 prerequisite)

[F46's native study](https://github.com/insightlabs38-pixel/zeros3/blob/3943a7839e44184dedd886991a7e26766ff18c2e/testing-harnesses/audits/F46/README.md) failed the 64GiB/4GiB <=2x commit CPU gate (11ms →85–93ms) despite exact and favorable sparse storage. Read actual candidate implementation: volLoadPages reconstructs all page rows and validates them; volWriteMap re-encodes and hashes every table and the concatenated exact map. Copy-on-write trees in [OpenZFS](https://openzfs.github.io/openzfs-docs/Basic%20Concepts/Copy-on-write.html) and [Linux device-mapper persistent metadata](https://docs.kernel.org/admin-guide/device-mapper/persistent-data.html) are appropriate architectural controls. A root referencing immutable table identities can avoid full-map CPU without claiming a digest of logical object bytes.

This is an isolated metadata lab reusing the actual F46 ZVT1 table encoding and 1MiB/1024-row table geometry. Compare eager full-table serialization plus whole-map hash against re-encoding one dirty table and hashing a typed flat directory of table digests/indexes. Each change derives the same directory commitment as a fresh all-table rebuild; the old directory remains immutable. Dense 4/16/64/256GiB controls, 12 matched trials. No native root publication or capability/verify/GC implementation.

| Logical volume | eager/dirty median ms | eager/dirty table+directory bytes |
|---|---:|---:|
| 4GiB | 0.91 / 0.138 | 430,107 / 107,676 |
| 16GiB | 5.96 / 0.121 | 1,720,431 / 108,108 |
| 64GiB | 18.56 / 0.173 | 6,881,775 / 109,836 |
| 256GiB | 65.10 / 0.182 | 27,527,151 / 116,877 |

Metadata cost alone satisfies the growth-ratio target here, but the required *native commit* gate is still unresolved; the eager validation/materialization step would remain if only the hash were changed. Next: new explicitly typed root directory that reaches all immutable page-table chunks, bounded immutable cache, dirty-table-only serialization and changed-page validation, retaining whole-tree deep verification and reachability. Preserve existing format readability and publication/crash guarantees. For very large/sparse populations, compare flat digest directory against an immutable bounded-fanout tree; do not equate a typed commitment with ordinary object SHA. Current DF135 source dry-apply of F46 also has four conflicts (source map, producer marker, adjacent authority and piece helper). This result supports the next architecture experiment but is not an accepted native modification. No cumulative work.
