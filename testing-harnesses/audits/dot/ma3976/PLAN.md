# MA3976: move admitted bytes between two stage-floor decisions
Only after MA3964 passes. Native control sees 24 KiB allowed staging;
paired guarded candidate initially sees 72 KiB, then the existing
space admission code reserves 48 KiB after the stock fit and before
the candidate fit. Observe actual accounting on ext4 pack writes and
deep reopen; hold the reservation through the maintenance pass.
This makes the guard prove it rechecks stock after newer pressure
rather than accepting the optimistic first stock result. Fixed,
deterministic test seam rather than a load/throughput claim.
