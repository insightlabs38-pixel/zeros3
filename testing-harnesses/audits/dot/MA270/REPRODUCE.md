# Reproduce MA270

The cache and reader definitions were mechanically extracted from MA263 exact source SHA-256 `b26615e9b7cd5afd684bbc91b75380ed4899ecd8de219912d4124e89460f8779`: `python3 code/extract.py path/to/zeros3.go code/cache.go`. Run `go test -race -v -count=3 code/cache.go code/ma270_retirement_test.go` (Go 1.27). Source model has only the native body cache and readers; outer epoch transitions are deterministic inputs. Mode 0 stock; 1 explicit retirement while never dropping a pinned allocation. The additional pass is a lab helper, not installed in the engine.
