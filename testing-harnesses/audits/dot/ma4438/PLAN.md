# MA4438: stream target-tier flags in verified resident locators
Resolve exact first-in-target/other-target booleans without allocating or
sorting every replica, confined to resident, already-indexed levels.
Unchanged fallback for persisted or run-backed locators and unchanged pack
validation. Use real duplicate packs, different tiers, missing targets,
selective retirement, and singleton controls; compare against old booleans
and exact production pack classes. Isolated measurements, not a default.
