# MA2185: Bounded price history for repeated missing CDC pieces

Use a fixed 16-slot local history inside feature-price construction for manifests with at least eight chunks. Reuse only when the digest and declared length match and the actual bytes compare equal. No source validation, ongoing CAS presence checks, persisted price format, or fallback changes. This does not add a persistent per-record cache.

[MA2183](../ma2183/) compared the map, one/4/16/32 slots and exact stock vectors, selecting the bounded option as the best tested trade-off. [MA2184](../ma2184/), with MA2179 in both arms, measured 37→11 pricing compressions and 36% lower median wall on the burst-repeated three-record fixture; the distinct compressed input was essentially flat. Treat that as a specific cold-planner result, not a general speedup.

Standalone patch on pristine DF81 4074ce8 produces engine 3620eead09dc91f0b4d68061a0d82bad888990aa. Do not stack stamped patches. If combining with the fresh-price reuse MA2179 or MA2181, assemble the generators once and regenerate source identity.

Twelve focus and ten race cases passed, with 144 exact proof/layout rows, 54 exact signed responses, both Linux builds and independent exact application. The fixed-history timing remains corpus-specific; this qualification is not a general speed claim.
