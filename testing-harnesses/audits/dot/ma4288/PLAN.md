# MA4288: test an authenticated, read-only single-chunk view for opaque pages

MA4270 removed the copy that joins an opaque page header to its payload.
The structured getter still allocates and fills a second slice after
the direct CAS reader already has stable verified bytes. In the
opaque Parquet range layer only, test borrowing the verified direct
range for an immediate Writer call. Never change the digest, component
length policy, backing read order, or descriptor authentication.
A large opaque page is commonly a multi-chunk virtual component:
keep the full verified getter for virtual/overlay/memory/callback
sources rather than treating a descriptor claim as authentication.

Use one clean owner build with a test-only switch on top of the
MA4270 direct-copy reduction. Leave the stock stat count deliberately
in this trial; a difference should be attributed to the clone, not
MA4272's lookup change. Test direct Arrow nested and a new medium
DuckDB nested opaque component, plus the known >256 KiB virtual
DuckDB fallback. Assert actual signed typed reads, exact verified source
operation counts, error before write, and stable bytes across source
close. Do not widen the borrowed getter to cursors using components
after ownership transfers. If there is a win, clean cross-build only
the truly useful scope later.
