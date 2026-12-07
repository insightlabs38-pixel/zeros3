# Reproduce MA264
Use MA262 early-dispatch preview SHA-256 `00998f7de9c2786005786e328a7e38c229728fac94c886b8e018dea50be9d568`. Copy Go test beside source. Go 1.27, ext4 TMPDIR, GOMAXPROCS=2, GOGC=73 and a pinned CPU pair. Run `go test -v -count=1 -run '^TestMA264HeadThenGetPanel$' zeros3.go ma264_head_test.go`.

Scenarios 0 cold HEAD only, 1 repeated HEAD without intervening purge, 2 HEAD→GET every time, and 3 HEAD→GET once per 8. Modes 0 and 2 are old-path A/A, mode 1 header-only candidate. Cold here means application cache, not cold filesystem page cache. Compare medians of matched wall and heap rows.
