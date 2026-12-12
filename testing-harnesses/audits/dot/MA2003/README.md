# MA2003: same-binary stock/stock timing calibration

Both arms are the same stock cache in the MA2001 signed workload.
Eight rotated pairs per size, with exact 312 responses per arm,
652 index calls and no backend GETs. The labels only reproduce
probe order. Recorded process GC count and allocations to help
recognize incidental variation.

| Warm aliases | CPU ratio second label / first | Wall ratio |
| --- | ---: | ---: |
| 32 | 0.311–1.298, median 1.064 | 0.296–1.254, median 1.048 |
| 4,096 | 0.753–6.017, median 0.973 | 0.789–6.052, median 0.963 |

The earlier small-cache 7% CPU penalty does not clear this
calibration. A few short wide timings also land within normal
same-binary variation, despite strong isolated lookup wins.
Retain that distinction; a longer clean stock/patch comparison
uses separately compiled sources and fresh processes.

Reproduce like MA2001 but add this test and run
go test -short -v -run '^TestMA2003SignedWarmStockStockCalibration$' -count=1 .
