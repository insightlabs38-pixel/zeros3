# MA3068 · Grouped LIST seek allocations

All 280 signed HTTP responses and nine exact method/cursor controls matched
across stock, two independent arms, their combination and unchanged A/A.
Fixtures used real paged namespace files plus post-checkpoint updates.

In five interleaved native method samples per arm, reusing the private
namespace table iterator saved 14,544→6,800 allocated bytes and 242→154
allocations per dense 44-group page. The late grouped page used 2,568→1,336
bytes; mixed groups 2,000→1,664. Flat, sparse and empty lanes did not
benefit from seek reuse. Timing differences do not separate reliably from
the unchanged controls; this is not a signed throughput or p95 result.

Reusing emitted strings saved less in most lanes (flat late 8,960→8,000
allocated bytes). Hold the wider refactor. MA3070 qualifies the independently
useful seek scratch change only; no cache, on-disk, cursor or default
threshold change is proposed.
