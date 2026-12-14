# MA3263: One in-flight hedge can serve the whole exact cohort

Test on DF97/98 with a laboratory switch. Key the in-flight
operation by object, size, exact range and all pending page
owners (up to five pages). A joiner receives the same read-only
result if the hedge wins, or keeps waiting for the original
fill. No completed result is admitted or retained in a cache.

| Same-page burst (16 logical reads) | Logical hedges | Hedge byte charge | Upstream requests |
| --- | ---: | ---: | ---: |
| Unchanged stock | 2 | 32,768 | 3 |
| Shared success | 1, with 15 joins | 16,384 | 2 |
| Shared failure, then original succeeds | 1, with 15 joins | 16,384 | 6 |

In the shared success case **all 16** exact reads finished before
releasing the original fill. In the failed case all waited, then
matched the original bytes. The six origin requests in the
failure case are the original plus five retry attempts of the
same logical hedge; the byte credit is not a transport-attempt
counter. [MA3265](../ma3265/PLAN.md) tests that tradeoff separately.

Normal and race matched these observations and passed the
existing disjoint byte bounds, owner-wins and close controls.
This is loopback evidence, not a real-provider p95 result.
[MA3266](../ma3266/PLAN.md) qualifies one clean stamp on DF97/98,
without a trial flag or new counters.
