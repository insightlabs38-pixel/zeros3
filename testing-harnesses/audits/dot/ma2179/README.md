# MA2179: Reuse the fresh CDC prices already written into feature cache

Pass the current feature pass's compressed prices to the CDC alternative and check them before recompressing the same bytes. Existing component-ID and CAS presence checks remain first. With the feature cache disabled or where the price is absent, the original compression/length fallback still runs. No record, cache payload, or pricing semantics change.

[MA2178](../ma2178/) observed the incumbent compressing the same missing raw chunks twice on an empty cache in two real reclaimed stores. The direct calls fell from nine/six to zero, all 56 full plans matched, and the two empty-cache median wall ratios were 0.786x and 0.878x. Already-warm pricing was effectively unchanged. This patches the two places isolated in that experiment without its counters.

Apply from pinned DF81 4074ce8 for engine 0c2ea3a9700f92613d7bb87246f73240dc13af90. This is independent of MA2160 and the warm summary reuse MA2177.

Twelve focus and ten race tests passed, with 144 exact proof/layout comparisons, 54 exact signed responses, both Linux builds and clean portable application. The C producer source stamp is regenerated, so installing this code re-keys C plan-cache entries once; encoded cache payloads and price semantics are unchanged.
