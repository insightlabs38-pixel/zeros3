# LR497: compare bounded logical heat to budget-filling controls

Reuse LR496's group-aware observation, exact signed archive trace and one bounded repack per cohort, with normal and disabled application chunk caches. Persist every resulting pack's size, predicted scores and held-out wrapped-byte counts so later ranking experiments can run without repeating the native work. These are generated fixture IDs, not user access logs.

Evaluate surviving physical-ID scores alone, the same scores plus a deterministic cheap-pack fill of unscored space, size-only fill, and 128 seeded random pack orders, all obeying the same pack-file byte budget. The earlier digest predictors remain capped at 256 and 4,096 counters and still rank by expected bytes per occupied pack-file byte. Also cap the old+fill control at the 256-digest predictor's actual occupancy, not merely the nominal limit. Whole packs are indivisible; report achieved occupancy and do not call a tighter-limit comparison exactly size-matched. The oracle row is a greedy retrospective score, not an optimum.

No device I/O, p99, data cache, or proof changes are being measured. Use LR496's scope and independent signed/deep proof controls when reading the ranking results.
