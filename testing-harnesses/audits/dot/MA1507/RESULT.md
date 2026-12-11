# MA1507: combined remote read-index positions and recency

One patch for DF71/72, combining [four-byte payload positions](../MA1499/RESULT.md) with [constant-time exact LRU](../MA1501/RESULT.md). Same verified immutable read-index bytes, same wire charge and cap, exact oldest-first victims, same sidecar format. No prefetch or allocation-budget policy experiments included. The common struct merges only the two already-qualified fields, with one fresh producer source seal and unchanged producer keys.

The combined source passed six focused tests normally and under the race detector. An in-process S3 origin served three rounds of 64 concurrent signed 4/16 KiB ranges through a native offloaded pack, every response matched exactly. The focused run issued 42 payload GETs on the first round and zero in both warm rounds. These are mock-origin calls, not WAN timings. The other controls verified compact offsets, 6,026-entry exact recency, concurrent cache hits, and raw and blocked offloaded spans. Both Linux architectures built and zero-fuzz application matched every tested file.

Use [remote-read-index-compact-lru-df7172.patch](remote-read-index-compact-lru-df7172.patch) instead of stacking the two standalone patches. Benchmark improvements remain the independently measured allocations and cache-lookup timings, not a combined signed throughput estimate.
