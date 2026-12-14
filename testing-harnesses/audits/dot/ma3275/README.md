# MA3275: Signed offloaded reads expose where exact hedge sharing applies

Compare the exact DF97/98 owner and the clean [MA3266](../ma3266/README.md)
engine. Each fixture publishes a real sealed pack into a signed
loopback S3 origin, obtains a verified remote read index, stages a
deliberately held speculative window, and fetches signed ranges
through the serving front end. Every result checks 206, exact
Content-Range and exact payload. Three repetitions per lane, 408
exact signed readbacks across normal and race; all warmed readbacks
also match. The held gate is a causal fixture, not a latency benchmark.

| Serving mode | Alternate GETs stock→shared | Signed readers returning before the held owner |
| --- | ---: | ---: |
| Exact-span control, whole-chunk cache disabled | 2→1 (32→16 KiB) | 2→16 |
| Default cache, concurrent partial requests | 1→1 (16→16 KiB) | 1→1 |

In the default control, repeated partial requests promoted to a
full-chunk path while the first span was pending. A follow-on
64 KiB origin range makes the pending shapes differ. The default
doesn't give sixteen identical alternate candidates, and exact
sharing alone can't remove that extra origin IO. The original owner
still owns its pending cached page in both variants. No default
p95 or bandwidth improvement is claimed. [MA3282](../ma3282/PLAN.md)
tests deferring promotion's cache-door mark until the span verifies.
