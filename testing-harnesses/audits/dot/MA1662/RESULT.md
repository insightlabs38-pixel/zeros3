# MA1662 | Empty-overlay fast path is not a listing win

On DF77/78, compare stock iteration, skipping empty overlay iterators, and skipping plus a single-table branch in the merged view. 6,144 native objects, with and without a persisted-generation overlay suffix; 48 direct list calls per iteration across plain, prefix and delimiter paths. Result fields and entries were hashed after timing, not pointer addresses. All 54 exact listing digests and 108 independent signed reads/list responses matched.

In the targeted no-overlay fixture, stock vs. the single-table branch was 14.15 vs. 14.24 ms median CPU and 9,121,896 vs. 9,118,944 cumulative allocated bytes. Wall changed by less than 1%. The differently loaded overlay fixture had shorter median in the trim-only control even though its empty-layer path was not modified observably; timing does not support a general claim. Hold both changes. The next test prices the response buffer and cursor string separately.
