# MA4718 complete: worker scratch cuts signed fresh-fork allocations

Test-only DF121/122 verifier twin. Each worker reused the existing
serving-FD holder and its packed read/decoded scratch. Full CAS,
whole-object SHA and MD5/ETag checks were retained. Five rotated
stock/scratch/stock rounds per lane used one signed batch each,
identical outcomes and 90 exact signed readbacks per lane.

| Fresh median | Stock A | Scratch | Stock A2 |
| --- | ---: | ---: | ---: |
| Normal allocation | 28.47 MB | 3.37 MB | 28.57 MB |
| Normal wall | 39.52 ms | 37.99 ms | 40.75 ms |
| Normal process CPU | 75.09 ms | 72.22 ms | 78.83 ms |
| Race allocation | 28.60 MB | 3.66 MB | 28.64 MB |
| Race wall | 174.45 ms | 70.73 ms | 162.76 ms |

Allocation fell in every fresh round in both lanes. Ordinary wall
and CPU beat both controls in four of five rounds; race beat both
in all five. Equivalent no-write reruns had no consistent effect,
as expected because they bypass verification. Race timing is not
production performance. [MA4722](../ma4722/PLAN.md) separates
FD reuse from scratch; [MA4724](../ma4724/PLAN.md) gates the
clean patch on those results and mixed-codec signed checks.
