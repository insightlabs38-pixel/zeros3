# MA755 recheck: freeze 2,048, not the larger or smaller cap
Same binary and measurement controls, three additional runs with no exclusions. Repeated cases: legacy 960, paged empty, paged 960, paged 6,144. The first run separately covers the paged 32-row control.
- Cap **2,048** allocated bytes 0.842 (27/27 paired wins) at 960 and 0.888 (21/27) at 6,144. Repeated CPU medians 0.984 legacy, 1.026 empty, 0.914 paged 960, and 1.021 paged 6,144. Timing is noisy; this is a memory choice with CPU guards, not a speed claim across all shapes.
- Cap 4,096 lost the over-cap memory gate on repeat (0.961), while 256 failed the two-size threshold. Use only a fixed bounded 2,048, no knobs. Legacy and empty allocation 1.000. Advance to clean qualification against MA754, not bare DF63.
