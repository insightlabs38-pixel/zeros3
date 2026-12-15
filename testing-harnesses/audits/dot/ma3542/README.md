# MA3542: oldest-first is not a free expiry policy
Ordinary/race matched strict scope, cap, no duplicates and an
independent exact bounded oldest oracle. Native selection only,
65,536 synthetic upload metadata rows. The logical size bias
(oldest deliberately larger) is a stress test, not physical
reclaim or user workload telemetry.

Dense target: stock median lock scan 5.6 us and one very overdue
upload selected; a 512-eligible probe took 63 us and still
selected one at the median. Exact oldest took 2.54 ms and chose
128 very overdue. Foreign-heavy: 135 us/31 overdue stock;
628 us/128 for the probe, 1.15 ms/128 exact. The below-cap
100-upload control always chose the same set.

Do not select a new expiry order from this. A useful fairness
bound may be possible but full ranking can hold the namespace
lock much longer, and logical selected bytes do not prove
reclamation. LR928 tests priority against independent archive
sizes and actual protected whole-hash sharing.
