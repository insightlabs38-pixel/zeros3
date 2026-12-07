# Reproduce MA268

Apply the selected patch with zero fuzz after MA267 SHA-256 . Exact candidate SHA-256 . Go 1.27, GOMAXPROCS=2, GOGC=73, ext4 TMPDIR, pinned pair. For exact native code copy ma268_exact_test.go and run the focused tests named in raw/exact-normal.log and raw/exact-race.log. Do not copy the alternative lab test simultaneously.

For the isolated lab copy only ma268_stale_offer_test.go onto unpatched MA263 source and run . Mode 1 early rejection, 0/2 reference controls. Counts are cumulative allocation in a forced stale or fresh lane, not long-running server RSS.
