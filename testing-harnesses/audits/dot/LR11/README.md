# LR11: speculative admission for authenticated remote ranges

**NEGATIVE_WITH_EVIDENCE against the general gate.** Soft probation is useful below a page-capacity cliff, not universally. Retain stock behavior; the four-mode native patch is a lab arm, not engine code to cherry-pick. [Six papers](SOURCES.md), [methods](lab/FROZEN.md), [reproduction](REPRODUCE.md).

| Mixed, 1 MiB | DF32 stock → soft requests | Transferred bytes | Weighted remote work |
|---|---:|---:|---:|
| Go | 84 → 36 | 4.65 → 3.87 MB | −41.87% |
| Kubernetes | 36 → 36 | 3.60 → 3.60 MB | unchanged |
| CPython | 36 → 36 | 3.34 → 3.34 MB | unchanged |

At 512 KiB the three work gains were 41.87%, 42.79% and 43.74%, with identical sequential request/byte counts for soft and stock. Hard 1/4 speculative quota raised 1-MiB sequential payload by 59–67%, and all-page second-touch could make tight-cache mixed worse. At 1 MiB soft's Kubernetes shaped burst p95 was +37.21% across just two repeats; requests, bytes and waits match exactly, so this is noisy evidence, not a demonstrated cache-induced p95 regression. Two families already failing the primary work gate makes that uncertainty immaterial to the no-promotion decision.

Eight-cap follow-up: soft eliminates 48 repeated fixed-size backend requests until stock can retain the recurrent set, which first happens at 1,152 KiB for Go and 1,024 KiB for the other two on this grid. Sequential counts are exact at every grid point. With the native 8-MiB local disk tier, the hard quota's 144 extra page misses on Kubernetes became local disk hits rather than extra remote requests; it still did more local work. Stock and soft had identical disk write counts and occupied bytes there.

Primary qualification: 264 fresh cache cases, 51,648 native authenticated range checks, every delivered byte compared. Attribution: 192 additional geometry cases plus 12 persistent-cache cases; two race-enabled screen/pending passes. Authentic archive bytes, controlled schedules and local shaping; no production workload or WAN claim.
