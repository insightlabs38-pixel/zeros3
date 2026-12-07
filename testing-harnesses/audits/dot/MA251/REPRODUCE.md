# Reproduce MA251

Use closed DF46's root test tree/data and current audit overlays. Lab patch applies to selected MA249 `69d4b3ac640df493398be7b353c1f67ab52f1fa1114c7f2ce6cf1e48a920016d`; run `go test -v -count=1 -run '^TestMA251(PairedMutableRootViews|MultipartToCurrent|StableRootScan)$'` with ma251_roots_test.go. Copy .go.txt files without .txt.

Selected patch applies instead to MA250 SHA-256 `aacaab9465b046df366caa028af80e958d5c99839c9d92a817691902e8d35ec1`. Add ma251_exact_test.go and inherited MA247/MA249 native tests. Native and focused race selector names are in evidence; Go 1.27, two pinned CPUs, GOMAXPROCS=2, GOGC=73, ext4 TMPDIR. Use SHA256SUMS before assembling archive parts.
