# MA3450: reuse the already fetched in-memory posting views
With the same capped score reserve and exact shortlist in both
arms, private stack slice headers avoid repeating feature-map
lookups during scoring. No candidate, vote, scope or input-byte
change. Wider sketches keep the existing access path.

Two SHA-pinned real families and two earlier-base orders each:
curl 7.31→6.40 and 6.39→6.01 µs, CMake 1.79→1.66 and
1.85→1.57 µs. 23/28 paired timings favored reuse, aggregate
allocations effectively unchanged. All 93 curl and 61 CMake
holdout rankings stayed exact in ordinary and race. These are
rank-call observations only. MA3454 qualifies clean reuse together
with the exact allocation-forward ranking option.
