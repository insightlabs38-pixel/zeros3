Base: closed DF46 through selected MA284, zeros3.go SHA-256 dbb6e078e8333886f0d3aeb6f11def87433e40679c9e8d62624b79300840b5e4. Apply patches/selected.patch; result SHA-256 5d563d8f795e3b9dc015b923088931732bc87c6f55ef6f2117a4b341abb49e9d. Copy code/*_test.go beside the overlay. Warm ext4 inventory reads, Go 1.27, GOMAXPROCS=2, GOGC=73, GOFLAGS='-p=1 -buildvcs=false'. Run:

    go test -v -count=1 -run '^TestMA285' zeros3.go ma285_parse_test.go ma285_stock_test.go

The discovery and first ablations use patches/intermediate-preview.patch, instead of patches/selected.patch (never both). Discovery used the earlier bench driver code/ma285_parse_bench_old.go.txt as ma285_parse_test.go, while the main driver adds path-only and decimal-only arms. Arm 0 and 2 are the same incumbent; 3/4 are the path-only and decimal-only arms. The main table uses raw/final-ablation.log on CPUs 3,4. 1 is the composed candidate. The two supplementary arms use the unmodified read path with just the one stated change. Frozen baseline parser is in ma285_stock_test.go, renamed from the pinned file. Payload bytes and exact reference digest are checked on all measured parse calls. The test path only creates scratch inventory files. No real provider is used.

On the full pinned repo test overlay with the MA283 and MA284 tests:

    go test -short -v -count=1 -run '^Test(MA285InventoryGrammar|MA283NativeVerifier|MA284NativeWireProof|DF38ManagedBackup|DF40ManagedBackup)' .
    go test -race -short -v -count=1 -run '^Test(MA285InventoryGrammar|MA283NativeVerifier|MA284NativeWireProof|DF38ManagedBackup|DF40ManagedBackup)' .
    go vet zeros3.go
    go build zeros3.go
