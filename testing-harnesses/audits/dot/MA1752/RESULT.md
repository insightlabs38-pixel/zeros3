# MA1752: does faster authority inventory matter to a whole mark?

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Four arms: stock; binary authority-piece marking only (MA1744); no duplicate group maps only (MA1751); both. Two healthy 480-object stores, one with grouped authorities only and one mixed with legacy files, with 360 real pins and 120 ordinary CDC roots per store. Nine interleaved four-arm passes per store. All 72 reports matched every field and exact keyed digests/lengths in the three liveness tables; survivor bytes were also checked.

| Whole mark | Stock | Binary only | Group inventory only | Both |
|---|---:|---:|---:|---:|
| Grouped, allocated bytes | 1,598,408 | 1,539,832 | 1,522,088 | 1,463,512 |
| Grouped, allocations | 8,533 | 7,388 | 8,505 | 7,360 |
| Mixed, allocated bytes | 1,845,088 | 1,788,496 | 1,776,928 | 1,718,352 |
| Mixed, allocations | 11,012 | 9,867 | 10,992 | 9,847 |

Combined allocation bytes fell 8.4% and 6.9% for grouped and mixed. Median elapsed wall time was 1.52→1.45 ms and 2.42→2.27 ms respectively, a narrower difference than the isolated inventory test. This is the complete mark and exact reachability tables, not the storage-writing/compaction phases of GC. Report the native whole-path savings, not the sum of isolated percentages.

Apply the test-only engine diff at the pinned source and copy the adjacent Go test into the full root package. `go test -short -run '^TestMA1752WholeAuthorityMarkPortfolio$' -count=1 -v` uses only deterministic native fixtures. Do not ship the test switches; use the independent qualified MA1744/MA1751 patches and regenerate one producer stamp if combining.
