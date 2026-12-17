# MA4872: isolate the typed descriptor conversion allocation
Extract the exact private audited serializer and types from MA4864
generated against the pinned owner. Use a synchronous hash sink rather
than HTTP transport, socket pools or response body retention. After
warming both JSON types, compare exact bytes and per-call allocation
for 0, 1, 3,073 and 8,193 references with a bounded no-GC window and
rotated controls. Normal and race, serial native locks as usual.

This prices the backing array only. The full signed live/retained/
snapshot/session behavior was separately validated in MA4864; do not
turn an isolated allocator result into a latency or candidate rollout claim.
