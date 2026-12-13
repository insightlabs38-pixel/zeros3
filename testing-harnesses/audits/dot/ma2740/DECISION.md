# Qualify actual pack publication, not only identity lookup

Use the same frozen pack inventories on both binaries. Measure a
384-new/48-repeat publication trace against an 8,192-pack base;
include smaller 768-pack control below the filter floor. Real
file staging, fsyncs, verification, registry insertion and reopen
are required. The first and the tail of per-publication latency
remain separately visible. Balance deployed stock and filtered
binaries; use a second stock label as the timing floor at scale.

Require equal final exact pack inventory and all sampled initial/
new payloads. Do not promote the hint if the small control or scale
p95 consistently loses; quantify cold filter construction and memory.
No timing claim from lookup microbenchmarks alone.

Use a 5% CPU or 8% wall threshold with at least five losses in six
pairs, before comparing against the stock/stock placebo. A separate
warning gate flags p95 loss >5% in at least five of six. The cold first
publication is reported without claiming six samples resolve its tail.
