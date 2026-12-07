Base: selected MA291 overlay on closed DF47, zeros3.go SHA-256 17d62665c87747549ef25e0625206d1cdc0f159ba59a39c7a4792a4919833744. Apply patches/selected.patch for final SHA-256 5063cfbdbcec9dba437e017824f5cd2326f178df6e334fcb588b80eddfcaeb61. The nonselected eager layout is patches/eager-preview.patch. Go 1.27, local ext4, GOMAXPROCS=2, CPUs 5,6, GOGC=73, GOFLAGS='-p=1 -buildvcs=false'. Copy code/*_test.go; the stock proof code uses the exact prior chain with names changed only.

    go test -v -count=1 -run '^TestMA293' zeros3.go ma293_stock_test.go ma293_parity_test.go ma293_native_test.go

For exact qualification use the full test overlay and new tests:

    go test -short -v -count=1 -run '^Test(MA293(ProductionParity|NativeContextCarry)|DF47(CtxCover|KeepRefusedForDeletedBytes|PresetKeep)|DF46ColdCarryTransports)$' .
    go test -race -short -v -count=1 -run '^Test(MA293(ProductionParity|NativeContextCarry)|DF47(CtxCover|KeepRefusedForDeletedBytes|PresetKeep)|DF46ColdCarryTransports)$' .
    go vet zeros3.go
    go build zeros3.go

The equal-record, no-alias proofs are unchanged. Previews and synthetic timelines are retained in raw/, but the main table uses timing-v2 and native.log.
