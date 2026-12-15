# MA3834: cold and warmed CAR index ownership
Use the existing lazy-index-only MA3806 arm, not its geometry fences.
Valid independent CARv2 roots serve exact header and trailer bytes.
With mixed header and real trailer demand, check that lazy construction
retains only required indexes and report actual digest-matched live memo
bytes, approximate cache charge, and diagnostic post-GC heap separately.
Compare both current default 96 MiB and a deliberately tight 4 MiB cap,
including repeated reads/warmed memo and unchanged on-wire format. No
new cache accounting ledger, disk format, or silent cap change.
