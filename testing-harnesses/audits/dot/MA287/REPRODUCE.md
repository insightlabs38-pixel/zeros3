Use exact DF46 with selected overlays ending at MA286, zeros3.go SHA-256 9d2f95c297e444f87f59cb5f3b7cc614bdf96370ff9bea401d21ea37b1e430db. Copy code/ma287_sparse_hash_test.go alongside. Go 1.27, GOMAXPROCS=2 CPU pair 3,4, GOGC=73, GOFLAGS='-p=1 -buildvcs=false', local ext4 scratch. Run:

    go test -v -count=1 -run '^TestMA287SparseHashCost$' zeros3.go ma287_sparse_hash_test.go

Each row: logical length, shape 0–4, round, arm (0/3 baseline, 1 larger reused buffer, 2 sparse), repetitions, native allocated bytes, total bytes received via explicit payload reads, extent query count and ns. Median ratios are same-round candidate divided by baseline. All file layouts are generated under t.TempDir, synced, read warm, and removed. A sparse file is defined by the actual extent behavior, not by a count of zero-valued bytes in the data. No replacement default and no real backup artifact access.
