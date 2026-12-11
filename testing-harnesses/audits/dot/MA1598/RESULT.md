# MA1598: lazy short-run workspace, independent holdout

DF73/74 with MA1596 in both arms. Allocate an optional workspace
only when a recycled task reads at most four records. The task
then owns its reader and short result/error slices for that run.
Longer runs use the existing path. Five interleaved pairs using
curl/Pingora release bytes; compare interleaved old chunks and
the original contiguous archive objects at stock run size.
80 exact signed whole or interior ranges.

| Layout | Short runs per four requests | Allocation count | Median paired allocation-byte ratio |
|---|---:|---:|---:|
| Fragmented | 404 | 8,398 -> 7,255 | .941 |
| Contiguous | 0 | 2,409 -> 2,406 | .986 |

Fragmented allocation count fell 13.6%, with 6% fewer allocated
bytes in the median. Median fragmented CPU .999 and wall .992;
no speed claim. Contiguous lane does not allocate a short
workspace. The lazy shape avoids charging every task an
embedded short buffer. Advance to clean combined qualification.
