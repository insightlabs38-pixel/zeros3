# Reproduce MA267

Apply `patch --fuzz=0 -p1` to selected MA263 base SHA-256 `b26615e9b7cd5afd684bbc91b75380ed4899ecd8de219912d4124e89460f8779`; exact result SHA-256 `f5efd7ba87d621e5401277c72bd55460fc57697a038a58dd19cdec32758ee617`. Use Go 1.27, two pinned CPUs, GOMAXPROCS=2, GOGC=73 and ext4 TMPDIR.

Run `go test -v -count=1 -run '^(TestMA267XDRepopulationAndGeneration|TestMA266PurgeSeparatesManifestFlightGenerations|TestDF42.*|TestDF45ProducerIdentity)$'` on the full checkout with current and inherited test. Run `go test -race -v -count=2 -run '^(TestMA267XDRepopulationAndGeneration|TestMA266PurgeSeparatesManifestFlightGenerations|TestDF42(Admission|Flight|VerifyIgnoresProgramCache|ServedReadsExact))$'`, build and vet.

For a standalone old or new case, copy only the corresponding extracted .go.txt to extracted.go beside the same test, then `go test -v -timeout=12s extracted.go ma267_cache_test.go`. Stock intentionally fails when an old result repopulates; candidate passes. The first uncorrected stock harness started a waiting non-scan case before releasing the old decoder. The final identical old/new harness orders the independent repopulation control first, so stock fails directly rather than timing out.
