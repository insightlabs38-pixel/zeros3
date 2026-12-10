# MA947: parallel ZIP workers for cheap work

Five paired timings per lane and arm followed exact whole native reconstruction. Arm 1 avoids new goroutines only for STORED/raw-only traversals. Arm 2 also avoids them when total DEFLATE work is below 128 KiB. Canonical read-ahead and output ordering remain unchanged. Ratios are candidate/baseline.

| Lane | Arm | CPU | Wall | Allocated bytes | Allocations | All CPU ratios |
|---|---:|---:|---:|---:|---:|---|
| entry-fanout | 1 | 0.949 | 0.956 | 1.000 | 1.000 | 0.320,0.815,0.949,1.049,2.194 |
| entry-fanout | 2 | 0.966 | 0.960 | 1.000 | 0.999 | 0.320,0.966,2.120,1.114,0.808 |
| stored-fanout | 1 | 0.724 | 0.776 | 0.663 | 0.126 | 0.724,0.682,0.990,0.782,0.677 |
| stored-fanout | 2 | 0.678 | 0.740 | 0.663 | 0.126 | 0.640,0.678,0.793,0.645,0.706 |
| tiny-mixed | 1 | 1.001 | 0.906 | 1.006 | 0.999 | 0.849,1.653,0.722,1.001,1.210 |
| tiny-mixed | 2 | 0.934 | 0.993 | 1.001 | 0.686 | 0.865,0.935,0.934,0.838,1.456 |
| wide-deflate | 1 | 0.895 | 0.893 | 1.000 | 1.000 | 0.524,1.696,0.662,0.895,1.148 |
| wide-deflate | 2 | 1.038 | 1.038 | 0.993 | 1.000 | 0.490,1.038,0.600,1.428,1.080 |

This is a direct replay screen, not signed-server qualification. Preserve the raw-only arm for independently signed whole and range controls; do not select the 128 KiB cutoff from this screen alone.
