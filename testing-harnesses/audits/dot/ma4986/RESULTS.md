# MA4986: exact quiet-pack merge, less sort movement

Compare the extracted stock (usage copies, indexed time map) to compact
ordinal/time records, independently with and without rolling window sums.
All 120 layouts and ordered probe traces were identical in ordinary and
race; both tests preserved missing-time behavior, chosen-pack filters,
stable ties and exact gains.

| Shape | Stock B/op | Compact B/op | Stock → compact ordinary median |
|---|---:|---:|---:|
| 64 actual ext4 paths | 53,104 | 28,312 | 135 → 104 μs |
| 1,024 actual ext4 paths | 1,025,608 | 457,032 | 3.05 → 1.58 ms |
| 8,192 controlled no-stat paths | 7,695,592 | 1,105,336 | 37.63 → 9.26 ms |

Three rotated ordinary measurements per shape; these test only the
selection function, not a whole maintenance pass. The rolling variant
did not consistently beat the simpler compact version on actual ext4
(1.82 ms versus 1.58 at 1,024). Pursue compact records alone in MA4996,
retaining filesystem observations and current eight-pack window price.
