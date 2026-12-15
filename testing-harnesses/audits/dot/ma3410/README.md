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

## Result
All signed mixed requests, exact reads, and unchanged-version
controls passed ordinary and race. Under native flush conditions
early signaling moved median ordinary PUT from 10.09 to 9.34 ms
but p95 from 11.50 to 11.96 ms. With an injected 2 ms per flush,
ordinary PUT median was 182.08→99.51 ms while p95 was
184.87→188.44 ms and total burst median 188.00→200.31 ms.
Idempotent median similarly 182.02→98.96 ms with the injection.
This is synchronized loopback burst behavior, four ordinary pairs;
not a stable p95/throughput improvement. Hold as a default.
MA3414 checks fixed offered loads and host dispatch lateness.
