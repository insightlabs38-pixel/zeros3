# Clean prune memo eviction directly from the plan
Drop the redundant array of selected 32-byte digests.
If the plan does not intersect the memo, publish nothing
and linearize only if the observed memo generation is
still current, retrying otherwise. For overlap, maintain
one immutable map copy and exactly the same cost accounting.
Evict planned rows on failures as before. No persistence,
manifest verification, or operation ordering change.
Existing memo, actual prune/replay/crash and shared snapshot
controls, normal/race, exact inverse and both Linux builds.
