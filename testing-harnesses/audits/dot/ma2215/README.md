# MA2215: Keep binary digests and liveness through remote offload planning

Two independent changes, four interleaved arms against one stock plan per fixture. First, consume the existing binary live tables rather than materializing hex maps and reconstructing a binary table. Second, observe packed manifest digest bytes directly for the existing ownership/cohort planner. The common test instrumentation also delays building the root string until a cold pack needs it, identically in every arm.

All 56 dry plans matched the stock report and the exact ordered bundle membership and prune cohort strings. Fixtures are 36 versioned writes (36 packs) and pinned nginx release tar history (15 packs). No origin uploads made.

| Variant | Versioned alloc / wall | Release alloc / wall |
|---|---:|---:|
| Binary liveness only | 0.719 / 0.927 | 0.805 / 0.917 |
| Binary root observation only | 0.818 / 0.890 | 0.649 / 0.812 |
| Both | 0.536 / 0.662 | 0.454 / 0.813 |

Ratios are paired medians; absolute stock medians remain sub-millisecond on these fixtures. Both-arm allocation improved in 7/7 pairs for each fixture, and wall in 7/7 and 6/7 respectively. Confirm actual apply, independent clean patches, stable root ordering, and larger fanout before a broader claim.
