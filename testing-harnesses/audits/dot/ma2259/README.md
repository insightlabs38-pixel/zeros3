# MA2259: Standalone inline in-memory one-part similarity extraction
Apply with zero fuzz to DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`
(engine `35aa81b3156f777d4d929b35fd3ea93998caff60`). Patched engine
`23d4bcf71e147ce2ae93ecbd7a95fb141a99a110`. The streaming patch MA2249 is not
included; this patch affects a different call path.

Preserve every b6 rolling feature and region/index feature. Exactly one work
partition uses synchronous calculation rather than a goroutine, semaphore,
secondary sketch merge and concatenation. Multiple partitions and custom
region generators retain their original paths. The single region's adaptive
cap is the original `2*MaxFeat+64` and normalization is intact, on its own
unaliased output.

All 432 native archive members had identical output, plus 17 purpose-built
threshold lengths in the oracle test and multi-part fallback. Paired normal
CPU ratios were 0.887 nginx, 0.680 zstd, 0.814 curl. The strongest repeatable
effect was allocation: bytes 0.727/0.716/0.687 and count 0.517/0.512/0.513,
every pair. The earlier MA2254 CPU magnitudes do not need to be claimed for
this independent run. See focused/race planner lifecycle and Linux build
receipts. This does not claim a 2× whole-optimizer improvement.
