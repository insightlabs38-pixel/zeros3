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
