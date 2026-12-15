# MA3410: signed burst holdout for follower notification

If MA3405 passes its failure and aggregate-boundary gate, run
same-owner signed bursts mixing ordinary PUTs and new idempotent
sync commits. Hold exact body size and key geometry. Setup before
the timed burst seeds the same physical chunk; post-burst reads
and explicit repeated commits compare bytes and version IDs.
Track durable units and per-operation p50/p95; compare genuine
local flush with a controlled added 2 ms latency in both arms.
The added delay is a condition, not storage-device performance.
Keep early notification experimental unless workload gains
also transfer outside this burst shape.
