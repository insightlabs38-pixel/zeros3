# MA3277: Compact dependency adjacency and selective digest indexing

The DF97 planner still builds a full digest roster and a slice per
base even with a single dependency. Compare exact stock DFS against
a compact reverse-insertion edge arena with first digest occurrence
preserved, and a second arm indexing only declared base digests.
Append order lets a base's head reject duplicate declarations from
the current dependent without a per-record scratch map.

Check exact orders on cycles, duplicate job digests, repeated bases,
missing bases, nil records, broad fan-out and representative mixed
densities. Run the owner's tests. Price only planner allocation and
CPU first; no default from synthetic graph timings.
