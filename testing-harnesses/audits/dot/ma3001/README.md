# MA3001 · Direct count clears the mixed-serving gate

Ten rotated triples per layout, two signed reachability queries
and 48 signed range GETs per wave, with an official libarchive
body as shared content. Every one of the 2,880 ranges and 120
query replies matched. This does not include or rely on the
held physical-order change.

| Layout | Batch CPU | Batch wall | Foreground GET p95 | A/A GET p95 |
| --- | ---: | ---: | ---: | ---: |
| Clustered | 0.680 | 0.723 | 0.768 | 0.887 |
| Interleaved | 0.740 | 0.786 | 1.039 | 0.943 |

Ratios are medians of matched candidate/baseline pairs. GET
p95 met the 1.05× gate in both layouts, but interleaved did not
get faster. Actual overlap varied as requests finished sooner
and differed in A/A, too; the primary measurement retains all
offered GETs. Native same-host workload, not an external
latency or SLA guarantee. Run the MA3004 composition gate
before promoting; MA2989 remains preferred until that passes.
