# Reproduce MA252

Use selected MA251 source `645dc0e172ad7036c4a85787b947d13dba2b086e8cf7dd43e01129bb42375114` and closed DF46 root tests/testdata. Apply either patch independently with patch --fuzz=0 -p1. Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs and ext4 TMPDIR. Copy source without .txt.
  
Lab: `go test -v -count=1 -run '^TestMA252ManifestMemoPanel$'`. Exact: use ma252_exact_test.go, ma252_guard_test.go, and inherited MA251/MA249 tests. Run MA252 exact test prefixes and the affected original Inspect tests; raw output shows full normal and race selections. Oversized and stale-result guard can run standalone as `go test -v -run '^TestMA252ForgoesInvalidatedOrOversizedProjection$' zeros3.go ma252_guard_test.go`. Verify archive SHA256SUMS before assembly.
