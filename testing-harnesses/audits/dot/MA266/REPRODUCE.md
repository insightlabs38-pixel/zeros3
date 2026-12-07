# Reproduce MA266

Use the selected MA262 exact `zeros3.go` SHA-256 `109f96379773673517a4d7a452e0d8b57d19fe58f2deb7d31994903214d32612` and closed DF46 root tests. Copy the test into the checkout. The stock expected-failure control is `go test -v -count=1 -run '^TestMA266PurgeSeparatesManifestFlightGenerations$' zeros3.go ma266_generation_test.go`; it fails at the channel wait for a distinct new backend call. Apply `patch --fuzz=0 -p1 < patches/selected.patch`; exact output SHA-256 `dd0e4aebf8f18ddf910c3594370bedcbeca102439bc361cc3aae3f51a47e3edd`.

Go 1.27, GOMAXPROCS=2, GOGC=73, ext4 TMPDIR, pinned pair. Exact normal runs MA266, P2 cache/served validity, mixed-format bundle and DF45 producer tests. Repeated race: `go test -race -v -count=8 -run '^(TestMA266PurgeSeparatesManifestFlightGenerations|TestP2_ManifestCacheIntegrityContract|TestP2_ServedManifestRejectsInvalid)$'`. Single-file `go build zeros3.go && go vet zeros3.go`.
