# F24-I003: exact bounded-memory mark via immutable locator ordinals
Independent unmodified DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Actual native verified sealed packs and locator: 101,298 distinct variable-sized records cut from genuine pinned CLDR/CRD source, 14 published packs including a redundant 128-record copy. Explicit 1,024 unlocated-but-live full-digest fallback keys and 4,096 negative controls. This is an isolated exact mark membership model, not ordinary CDC or an entire native namespace/GC workload. Compare current dense exact digestTable with three exact alternatives under one immutable native locator snapshot:

1. Per-pack sorted 32-bit payload offsets plus mark bitset, after native full digest lookup.
2. Exact Elias–Fano-style monotone offsets with unary high bits, packed lows and sparse zero-select checkpoints; same full digest lookup and exact bit ordinal.
3. Direct per-in-memory-locator-level primary digest ordinal, using the existing exact full-SHA binary search over native index partitions and filters. No extra expensive offsets; keys not found in in-memory levels use full-digest fallback. Disk/run levels explicitly not assumed to expose stable ordinals.

Read every candidate and negative, plus shuffled repeated membership queries. Every exact outcome agrees, including redundant copies/fallback/negatives. Memory is retained backing arrays and estimated fixed structures of mark data only; native locator already resident in stock and candidate, no claim about whole-store RSS or existing persistent graph refcount/lengths.

| Density | Digest table bytes | Sorted offsets | Succinct offsets | Direct primary slots |
|---|---:|---:|---:|---:|
| 5% | 309,016 | 577,176 | 209,968 | 72,200 |
| 25% | 1,312,464 | 577,176 | 209,968 | 72,200 |
| 75% | 4,124,696 | 577,176 | 209,968 | 72,200 |
| 100% | 5,141,456 | 577,176 | 209,968 | 72,200 |

The direct slots beat both standalone offset indices and require up to 71.2x less retained mark capacity than digestTable; they include the actual 1,024 fallback digests. At dense 100%, 319,254 shuffled lookups consume 24.9ms stock vs 62.6ms direct slots, while offset/EF take 110/106ms. At 5%, stock 8.2ms vs direct 44ms. First independent primary run confirms both sorts/EF exact size and slower queries; variable CPU including background contention and conservative EF construction validation. Full-graph iteration, counts, manifest lengths, stable generation ownership, mixed locator tiers, and concurrent mark/publish/sweep remain unqualified.

Research: [Roaring density-adaptive bitmap representation](https://arxiv.org/pdf/1603.06549) distinguishes dense bitsets from sparse/run containers; direct ordinal bits are a natural dense mark once identity is supplied by an existing locator. [Succinct dynamic ordered sets with random access](https://jermp.github.io/assets/pdf/papers/succ2020.pdf) explains monotone integer Elias–Fano and predecessor tradeoffs. Here avoiding a second offset search entirely dominates compressing its representation. This is exact SHA lookup, not truncated digests, probabilistic liveness or replacing authoritative proof.

Resolution: compelling memory-constrained mark candidate; direct primary slots are the useful first design, not EF offsets unless on-disk locator ordinal support demands them. Existing digestTable remains faster, so an adaptive pass memory-pressure strategy is more appropriate than a universal default. No production patch or cumulative work. Preserve exact prototype and full proposed successor conditions before any GC integration.
