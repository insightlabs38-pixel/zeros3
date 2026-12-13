# MA2582: qualify a compact ordered source-holder table for directory sync

LR755 observed up to about 23 million potential linear source
membership probes for roughly 46 thousand wanted CMake digests
across 1,000-file windows. Materialize only needed associations
for the exact current window. The two-pass builder uses one
uint32 offset array as the fill cursors and a uint16 file-ID
array. Keep original first-holding-file order and subsequent
fallbacks, still validate content bytes and old liveness rules,
and return the exact same delivered set. Native window cap is
1,000 files, comfortably below the holder ID range.

Independent audit patch on the official close plus MA2581's
descriptor-state change; no owner-branch edits, new wire
protocol, or performance claim before checking real signed
schedule and fallback fixtures.

All four focused groups plus two race groups passed. The holder
roster matched insertion order and all alternates at 0/1/32/128/
1,000 files, and the signed window, mutation and existing fallback
tests remained exact. At 1,000 files the constructed fixture held
11,185 digests and 16,000 references in 76,744 B of two packed
arrays, before the digest index and receiver metadata. See
MA2583 for a separate full signed throughput A/A/B; do not claim
end-to-end improvement from this functional qualification.
