# MA2907 · Native applied typed scratch against sealed raw scratch

MA2901 isolated a large temporary row-slice cost after raw-buffer
reuse. This run compares the bounded typed scratch with the exact
qualified MA2899 raw-scratch engine, not original DF91. Share the
typed rows only on the existing mostly-stale eligible branch and
retain at most 65,536 entries of scratch between victims. Raw frame
ownership and all checksum, retention, append and sync behavior
stay identical. Require exact physical grouped trees, reports, exact
signed survivors, and focused deep verify. Report real whole
compaction allocations and wall separately from the MA2901 kernel.
