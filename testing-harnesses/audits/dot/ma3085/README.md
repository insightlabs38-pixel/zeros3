# MA3085 · Root/history map unification held

All 39,060 actual grouped mutation members retained exact per-request
results, current payloads and verified historical payload bytes
before and after reopen. The comparison included rejected conditions,
duplicate deletes, same-key recreates, first inserts and A/A.

The unified map used 10.6% less cumulative allocation on wide long
keys, 2.7% less on wide short keys, and 8.2% less on repeated long
keys, all five pairs each. Fresh inserts allocated 1.1% more bytes
and paired CPU was 87% higher versus 17% variation in unchanged
A/A. Those timings are not enough to choose a general replacement.

Keep the original visible-root map. MA3089 separately tests skipping
empty history work and removing the extra scoped string without
widening fresh-insert state.
