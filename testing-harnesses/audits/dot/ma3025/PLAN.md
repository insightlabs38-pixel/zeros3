# MA3025 · Choose private scratch size once for a warm catalog

MA3023 sized each descriptor read separately and mixed catalogs
could allocate twice. Before the scan, inspect only the known
memoized frame lengths under one bounded lock. Use a 64 KiB+1
buffer only if every present canonical memo in a short catalog
is known and small; otherwise keep the original 256 KiB
buffer for the whole scan. On missing/changed bytes, hashing
and full decode still run exactly as before. Test both mixed
orders, a larger uncached control and real page/descriptor
replacement. No global memory pool or authority changes.
