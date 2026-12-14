# MA3283: Choose a bounded selective digest index for dependency ordering

MA3277 showed that a compact reverse-edge arena helps several
dependency shapes. Indexing only declared base digests was strongest
on sparse and shared-base graphs, while a forced selective index
cost more CPU than the full arena on the mixed graph. Test building
a count of only the first 4,096 distinct declarations, falling back
to the full index on the next one. Reuse counts to reserve adjacency
only for actual live references, capped by roster width. Ignore
counts from out-of-scope digests and preserve each first occurrence.

Compare exact DFS order (including cycles and repeated/damaged
records) and duplicate-stock timing/alloc controls. Pinning a threshold
is an experiment, not an adopted runtime policy; grade any clean
patch on real dependency distributions and an exact proof pass.
