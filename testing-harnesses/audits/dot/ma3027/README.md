# MA3027 · Hold lower admission cap under mixed signed load

The qualified MA3021 engine handled the same offered four
queries and 48 range GETs per trial through one slot or
the default two, on two Go processors. All 1,728 ranges and
144 query replies were exact, and every slot released.

| Layout | One-slot GET p95 | A/A GET p95 | One-slot query p95 | A/A query p95 |
| --- | ---: | ---: | ---: | ---: |
| Clustered | 0.951 | 0.859 | 1.251 | 0.947 |
| Interleaved | 0.761 | 0.705 | 1.468 | 1.603 |

Ratios are medians of matched pairs. The apparent improvement
in short GET tails was weaker than A/A in both layouts.
Query p95 rose in all 12 candidate pairs; interleaved A/A
was also unstable. This is not a basis to advertise a
foreground improvement or to reduce the default cap.
