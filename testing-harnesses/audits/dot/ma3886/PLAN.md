# MA3886: distinguish candidate adjacent records from actual read calls
MA3866's observed sparse accesses are overwhelmingly single-record,
whereas cold dense materialization has contiguous records. Before
crediting coalescing potential, count existing native pack reads,
runs, verified records, and physical transferred bytes for the exact
same fixture. Include decoded warm zero-source control. No changed
runtime, fixture-specific request counts are not provider GETs, and
no claim of generally available coalescing opportunity.
