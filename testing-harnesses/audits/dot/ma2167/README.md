# MA2167: Size a decoded authority piece table from the checked count

The ordinary complete decoder already checks the record CRC, count limit and minimum bytes per typed piece. Reserve the checked piece count for bounded, multi-piece records before decoding the same entries and checking their lengths. Keep legacy fallback growth for oversized records and the original zero/one-piece behavior. No data, parser-validation, frame or product-format change.

[MA2163](../ma2163/) isolates the full-detail path: on real grouped reads, allocation fell about 32% at 64 pieces and 54% at 4,096; both grouped and legacy paths preserved exact data. The generation-only experiment is independent, still under durable writer evaluation and is not part of this patch.

Apply from pinned DF81 4074ce8 for engine 6b4bcb450617083a49420cf964dee67477873501. The patch is independent of MA2160.

Thirteen focus and eleven targeted race cases passed, plus 144 exact proof/layout rows, 54 exact signed responses, both Linux builds, and independent exact patch application.
