# MA3407: control physical layouts when profiling first-touch replay

MA3401 compared paths with different authenticated segment work,
so its dense/sparse time difference is confounded. Clone one
verified published store twice, run the same number and sizes
of root updates (spread across every key or repeated on one
eighth), and require matching open/sealed counts, entry counts
and unit counts. Report actual file sizes. Use a test-only
segment limit to keep layout stable, verify exact shared state
outside profiling, then sample warm opens in A/B/B/A order.
No claim about default segment policy, cold I/O, or a patch.

## Matched warm profile
Both clones had exactly one unsealed segment, 25,344 rows,
8,448 publication units, 3,793,913 segment bytes and a 152,064 B
suffix. Exact logical replay matched each live fixture. The two
dense samples were 30.8/33.6 ms per open and ~23.56 MB allocated;
sparse samples 20.8/23.5 ms and ~21.2 MB. Repeated warm samples
and varied key coverage only; do not extrapolate to default
segment size, physical I/O, or cold cache.

The earlier reversed result did not carry into the matched-layout
test. Shared-view work accounted for approximately 54–64% of
all sampled CPU inclusive. Full segment validation remained
prominent even after controlling layout, so MA3412 prices the
unit reader's copies and scratch without dropping authentication
or altering I/O. Do not add overlapping inclusive percentages.
