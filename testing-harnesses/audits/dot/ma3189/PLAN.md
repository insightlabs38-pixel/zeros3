# MA3189 · Repeated-session sharing after compact keys, plus independent holdouts

Compare equal compact UUID/guarded key representations, independently of the
raw index experiment. Run two balanced pairs in each of authentic CMake,
curl and libarchive namespaces. Report cumulative allocation and precise
live heap/proved pages; measure opens separately from signed lookups. The
smaller archives test where the key guard stays off. Add separate native
controls for legacy snapshots, four concurrent opens, rejection of a fifth,
distinct IDs with equal content, and page-loss errors. Preserve per-token
accounting. Enable only in the experimental harness, no default change.
