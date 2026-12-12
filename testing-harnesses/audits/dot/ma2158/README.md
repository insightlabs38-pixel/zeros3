# MA2158: Preserve typed identities during publication closure checks

Pin and delta records already carry typed component identities. Do not allocate hex component strings just to parse them back before calling pin/stat. For the representation form, use the same validated closure after checking its declared bases rather than decoding it twice. The patch still validates all dependencies in order, pins before checking, checks expected lengths and leaves all format fences and publication sequencing in place.

[MA2153](../ma2153/) measured 22–52% less closure-check allocation for tested pins and 50% less on a representation. This is a closure check, not an end-to-end write-throughput claim. [MA2156](../ma2156/) is independent staging and was intentionally not folded into this patch.

Apply on pinned DF81 `4074ce8`, engine after application `80cdf1076ef2afc43f6c1249ef8af8982d1c35a9`. The targeted suite includes refusing incomplete closure, delta lifecycle/reclaim, multiple representation kinds, concurrent operations, and grouped legacy fallback alongside release proof and signed-response controls.

Thirteen focus and eleven race cases passed, with 144 proof/layout comparisons identical to pinned baseline, 54 exact signed responses, both Linux builds, and fresh portable application.
