# LR446: full reads tie recall when the sparse cache fits

**Decision: no automatic recall.** Two pinned release archives,
2 MiB local cap and four reopen phases; each phase has four verified
signed reads at 25%, 75% or 100% of the same object. All 192 checks
matched and all 12 arms passed deep Verify. Initial common offload
excluded. Each policy's measured transfer occurred in its first phase;
subsequent reopens did not fetch more because the data fit.

| Request | nginx sparse / recall, inbound bytes | zlib sparse / recall, inbound bytes |
|---|---:|---:|
| 25% | 442,368 / 1,280,447 | 393,216 / 1,507,540 |
| 75% | 1,048,576 / 1,280,447 | 1,146,880 / 1,507,540 |
| 100% | 1,281,619 / 1,280,447 | 1,508,920 / 1,507,540 |

Full-read difference was 0.1%. The local allocation was identical for
zlib and differed by one 4 KiB block for nginx on full reads. Sparse
residency occupied measurably less at 25% and 75%. This only shows
transport and settled on-disk bytes on loopback. Whole recall can still
be useful for explicit offline availability or a workload that cannot
keep the relevant pages in its assigned cache, which this stable
fit case does not test. No general network latency or default change.
