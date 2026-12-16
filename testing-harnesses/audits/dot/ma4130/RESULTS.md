# MA4130: raw new model records explain the Pythia growth

Three actual pinned short Pythia snapshots, same object sizes and
unforced mixed/archival admission as MA4104. Account physical pack
records one by one, resolving actual verified model dependency
digests and direct/superseded CDC ownership. Read-only original
pack layout, then native apply, then exclusive GC/repack/compact.

| Record category | Before apply | Just applied | After exclusive reclaim |
|---|---:|---:|---:|
| Switched objects' old DEFLATE CDC | 17 / 955,499 B | 17 / 955,499 B, unmarked | 0 / 0 |
| Ordinary live DEFLATE CDC | 10 / 480,445 B | same | same |
| New verified model components | 0 | 18 / 1,576,291 B, raw | same |
| Original inline manifests | 3 / 1,419 B | same | same |

Old switched CDC digests really disappear. They do not explain the
post-reclaim growth. Newly published raw records cost 620,792 B
more than the removed DEFLATE records, including their record
framing. Adding 160 B for the two additional pack files explains
the full 620,952 B pack file length difference. Block rounding
then makes the pack growth 626,688 B; the body file adds 4,096 B.
Both mixed and archive show the same physical outcome. CDC and
mixed-without-representations remain unchanged.

The observed sink follows the source default: the representation
builder uses ordinary ingestion for these sizes, which publishes
direct packs without compression. The planner quotes new candidate
components with projected compression. This harness's exclusive reclaim selects
partly or wholly dead packs, leaving fully live raw output here.
[MA4134](../ma4134/PLAN.md) tests whether the required compression
is recoverable and counts its rewriting cost. [MA4152](../ma4152/PLAN.md)
isolates a representation-only initial compressed publication trial.
No blanket PUT compression or GC rewrite is proposed.

All twelve phase/accounting rows matched ordinary and race exactly,
alongside exact signed current and direct verified archived scopes.
