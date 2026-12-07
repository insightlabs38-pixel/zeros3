# Reproduce MA273

Apply selected.patch with zero fuzz after MA271 SHA-256 `3e3added4bdd1b4ae3d1246e78bb23923b9a53ebc8aef268720c4f9d78a0b576`; exact candidate `d1a68c6f0fd82ef53566ddc62531ba71a3033e40b1a3b00a15eb94b9cbce0c32`. Go 1.27, ext4 TMPDIR, GOGC=73. Native tests use two pinned CPUs and include closed DF46 tests plus all three MA273 Go test files. See raw exact-normal.log and exact-race.log for selections.

Isolated measurements: `go test -v -count=1 -run '^TestMA273ExhaustedFirstChunkIngest$' zeros3.go ma273_stock_test.go ma273_ingest_test.go`. Longer confirmation substitutes ma273_confirm_test.go.txt (rename to .go), run with GOMAXPROCS=1 and one pinned CPU; prime the old pool before timing. Mode 1 candidate; 0 and 2 stock A/A. The first draft extracted additional declarations into the stock wrapper; corrected extraction to just the function before qualification.
