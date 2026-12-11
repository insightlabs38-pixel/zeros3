# MA1650: bounded block staging for long validated segment lists

DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`.
Leave lists of up to 1,024 validated records on the incumbent
path. Longer active-segment scans write fixed blocks and flatten
once into an exactly sized entry array. No file size estimate is
trusted, and byte checks, order, and exact duplicate detection
are unchanged.

| Valid segment | Stock -> trial allocated B | Entry capacity | Median CPU |
|---|---:|---:|---:|
| Dense, 8,193 records | 2,712,984 -> 1,771,240 | 9,216 -> 8,193 | 3.71 -> 3.08 ms |
| Variable, 706 | 168,504 -> 168,504 | 1,024 -> 1,024 | 2.72 -> 2.76 ms |
| Wide after narrow, 640 | 168,536 -> 168,536 | 1,024 -> 1,024 | 2.73 -> 2.63 ms |

Seven interleaved pairs per shape, identical ordered entries
and six exact signed reopens. Dense cumulative allocation fell
35%; count did not fall. This avoids [MA1647](../MA1647/RESULT.md)'s
early hint over-allocation. Test the combined allocation effect
in actual owner and shared opens before selecting a clean patch.
