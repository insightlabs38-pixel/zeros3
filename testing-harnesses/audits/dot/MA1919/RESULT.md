# MA1919: Hold out total similarity stage reuse from phase-only speedups

Build a real prior index for 2,048 native objects. Keep its catalog and
posting run immutable, inject a deterministic valid retirement set
with some reactivated IDs, and produce a full staged successor with
real catalog validation, hardlinks, sync and staged publication. The
current pointer is not touched. All 16 successor output proofs matched.

| Retirement shape | Whole stage CPU, stock→batch+cursor | Wall |
|---|---:|---:|
| Dense stripes | 1.01→1.01 ms | 4.83→4.39 ms |
| Dense cluster | 0.70→0.67 ms | 4.10→3.73 ms |

Four rotated pairs, wall includes stage I/O. This small real cohort
does not show the large phase-only CPU percentages from MA1914.
MA1917's isolated result is therefore not a whole-stage speed claim.
