# MA142 two mechanisms: native proof results

Instrumented 192 local proof trials found a single pack needed 96 versus 2 opens, four grouped packs 384 versus roughly 6–8, and deliberately alternating packs 384 versus 384. Existing tier checks, all record digests and the missing/corrupt/reloaded fallback tests stayed exact. Tracing was disabled for the timing lanes; noisy initial wide cells appeared slower.

A same-fixture 240-trial paired replay at 64 KiB did not reproduce those wide wall regressions: median paired ratios .925–.997× with GC disabled and .844–1.023× with normal GC, across warm and cold-local runs. These are proof-loop measurements, not full tier maintenance or real cloud latency.

A separate proof-only loose body prototype streams SHA-256 instead of retaining decoded bytes. Lazy allocation uses a stack-sized 4 KiB span first, then a reusable 32 KiB worker span after two full reads. In local 96-file tests, cumulative allocation for 64-byte / 4 KiB / 64 KiB / 512 KiB bodies was 83,712 / 501,504 / 7,112,632 / 51,158,072 B previously and 14,592 / 14,592 / 47,360 / 47,360 B in the refined lane. Empty/corrupt/missing and nil-owner cases matched ReadFile's accepted digests. Combined refined native remote overlay, tier rebalance, race and build qualification pending.
