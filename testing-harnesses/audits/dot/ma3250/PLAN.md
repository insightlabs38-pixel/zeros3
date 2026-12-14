# MA3250: Separate expiry, whole-pack drops, and live-byte rewrites

MA3245 observed combined physical reclaim after expiry and live
repack. Run expiry alone, formally check the local sealed extent
sum is unchanged, and reopen with old upload IDs still gone.
Run an online pass with mixed-pack repack disabled, then
enable up to eight. Independently prove affected sealed extents
and shared ordinary/part payloads at the end. Compare the same two
pack target shapes. This distinguishes journal visibility from disk
reclamation, and dead-only file retirement from live-byte copying.
The pack result must agree with an independent hot-tier directory
listing, not just the currently visible locator. Count all valid
sealed pack files directly so a retired but still linked file cannot
look like recovered blocks.
