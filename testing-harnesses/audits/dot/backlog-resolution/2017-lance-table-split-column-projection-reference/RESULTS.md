# Results

All 12 actual external projected table snapshots independently copied and exact live rows/row IDs/retained index queries. Repeated baseline selected closures 7,779,777→5,006,413 target, 4,991,431 original retained exact. Data file counts 192→96 across cells. Historical split-column sources drop entire unused column files; size_plus-only retains newly added separate physical file per fragment. Useful complement to physical file projection, not a native writer.
