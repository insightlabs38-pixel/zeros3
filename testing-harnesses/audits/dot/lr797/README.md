# LR797: pair digest partition widths on real release inventories

The LR792 width experiment showed a lower cost on moderate inputs
with wider buckets but a crossover at 524,288 records. This run uses
seven counterbalanced blocks of three independent processes per real
archive, one compiled binary and 140 ms per measurement. Ratios are
medians within blocks, relative to the 8-bit partition.

| Release-member cohort | References | 10-bit ratio/wins | 12-bit ratio/wins |
|---|---:|---:|---:|
| curl 8.23.0 | 4,295 | 0.591 / 6 of 7 | 0.462 / 6 of 7 |
| CMake 4.3.5 | 8,192 | 0.704 / 6 of 7 | 0.451 / 7 of 7 |
| CMake 4.3.6 | 8,192 | 0.677 / 7 of 7 | 0.451 / 6 of 7 |

All output digests and lengths matched stock, including under race.
Allocated bytes were effectively identical at ~156 KB and ~295 KB
respectively, which does not account for the wider fixed stack
arrays. On these real moderate streams wide buckets are promising,
but this is the partition phase, not a reason to replace the working
8-bit engine guard at all sizes or promise faster full exports.
