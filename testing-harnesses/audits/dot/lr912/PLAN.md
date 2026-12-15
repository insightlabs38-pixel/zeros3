# LR912: reverse signed CDC control order and widen the raw holdout

LR908 used separately compiled stock/direct binaries and
matched every official OpenWrt signed object and on-disk byte.
The direct arm was always in the middle, and even four of six
inert gzip cases ran faster. Observe both orders before taking
any timing difference as a general gate win.

The DF99/100 and DF103 declarations of cdcCut, cdcScan,
findCDCBoundary and ingestPipelinedTo match byte-for-byte.
Recheck with DF103, keeping per-arm clocks and native select
counts, rotating order in fresh signed stores. Add a separate
SQLite workload built from pinned real source files, labeling
dense and reclaimed-page layouts as constructed holdouts.
Require exact signed bytes, chunk IDs, physical footprint
and no gate selection where the data is unsuitable.
