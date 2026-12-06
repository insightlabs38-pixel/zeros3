# MA185: release only encoded windows independent of all verified outputs
Qualify the explicit-codec fast path for tight pipelined reads over MA184. Preserve raw/mixed aliases, serial run cache behavior, current range length and SHA validation, retry/fallback, and cancellation. Compare signed whole/partial GET controls and measured queue backing allocation on real and synthetic packs.
