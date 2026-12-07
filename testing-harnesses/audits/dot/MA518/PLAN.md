# MA518: allocate fixed-width values once, only for short ranges

Independent over selected MA511. Use known fixed-width record count only after the first actually loaded record affirms the width, and only for ≥16 values totaling at most 64 KiB in a short (≤8 KiB) partial request. The ordinary dense reader, large pages, zero/tiny requests, and variable-length value storage remain unchanged. No wire change, no additional estimate-driven reads.

Test exact bounds and variable fallback. Use authentic DuckDB HAR plain/Zstd and independent PyArrow plain/Snappy controls, 1/4 KiB and unchanged 64 KiB, with exact bytes and roots, six process pairs including identical-binary alias. Qualify ≥10% stable allocated bytes reduction on two real appropriate short lanes or isolate a narrower meaningful corpus; require useful magnitude and no credible ordinary control regression before any forward selection. Keep the patch and data even if a broad default is unwarranted.
