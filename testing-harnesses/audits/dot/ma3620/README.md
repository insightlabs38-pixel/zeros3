# MA3620: clean read-only history selection before prune
Capped prefix borrowing for sequence-ordered cohorts that
select by count or contiguous cutoff. Non-contiguous time
selection allocates only chosen pointers. Out-of-order
sequence falls back to the old sorter. If every historical
row is protected there is no sort or copy. Only internal
read-only traversal borrows the snapshot; no shared
backing array writes, format, journal grouping or policy.
Ten ordinary and nine runtime race groups, exact producer,
forward/inverse and both Linux builds. Real prune/reopen,
prefix scopes, shared roots/snapshots, strict cutoff and a
clock step all passed. MA3610 measures selection allocation;
not a whole-prune wall time or reclaimed-disk claim.
