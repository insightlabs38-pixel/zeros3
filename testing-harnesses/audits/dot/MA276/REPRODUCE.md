# Reproduce MA276

Apply the selected patch with zero fuzz after MA273 exact source SHA-256 `d1a68c6f0fd82ef53566ddc62531ba71a3033e40b1a3b00a15eb94b9cbce0c32`. Candidate SHA-256 `7a814bf38b7d166fe128b638699cce9319b21a8a073cc3a70df36ec8e1b564e0`. Go 1.27, GOMAXPROCS=2, GOGC=73, pinned pair, ext4 TMPDIR. Full root also needs inherited MA273 guard tests. Consult raw normal/race/build/vet outputs for selections.

For isolated exact measurements copy ma276_cdc_test.go plus ma276_stock_test.go and run `go test -v -count=1 -run '^TestMA276FrozenGearScanPanel$' zeros3.go ma276_cdc_test.go ma276_stock_test.go`. Modes 0/4 stock, 1 selected, 2 aggregate flag, 3 group+flag. The unselected multi-arm lab .txt is instead run alone with the original pre-MA276 source and one pinned CPU. Table medians are ratios of paired repeats, then medians across the six cells in each family.

Large raw logs are split into ordered .part-NN files; concatenate by filename to reconstruct before parsing.
