# Causal compact route: strong conditional cold-input improvement
44 actual chronological coordinate generations, 88 original native query receipts plus 1,584 independent controlled row/column/rectangle queries, exact original semantic bytes including explicit zeros. All conservative page selections reconstruct exact results; no future coordinates used. Distinct compressed routing frames across all generations: row/column exact band1 2,034B, band16 662B, band64 384B, bounding boxes367B, full compressed coordinates92,382B. The sum of successive changed routing frames equals distinct stored routing bytes in this history.

Cold logical mean bytes (routing + required coordinate pages + state/value):
| Query | Full raw | Full compressed | Band1 | Box |
|---|---:|---:|---:|---:|
| original native88 |160,408|46,660|16,773|21,901|
| row1 |162,816|49,068|24,256|33,534|
| col1 |163,919|50,172|27,268|160,108|
| rectangle1 |154,473|40,726|3,419|24,131|
| row256 |174,006|60,258|55,209|54,436|
| col256 |182,727|68,979|78,452|181,697|

Band1 exact per-axis incidence is conservative rectangle intersection: empty point can still cause selected pages (0.21 average vs exact 0). Column-heavy wider queries may favor full compressed directory, coarse boxes cannot route narrow columns. Cold query data accounting not physical network, warm cache not modeled. Strong candidate for immutable native route sidecar with proven relation and adaptive broad query fallback; actual native sidecar2392 queued.
