Base: selected MA290 on DF47, zeros3.go SHA-256 056eca6048f46eaacbec04efc35e5ae85310d7cea865296cc5414a0e07bdade0. Apply patches/selected.patch for final raw 17d62665c87747549ef25e0625206d1cdc0f159ba59a39c7a4792a4919833744. Previous branch-mixed preview is patches/intermediate-preview.patch and is not part of the selected chain. Copy code/*_test.go. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2, GOGC=73, local ext4 scratch. Local exact comparisons on CPUs 3,4; main native suite on CPUs 0,1.

    go test -v -count=1 -run '^TestMA291(Production|Native)' zeros3.go ma291_stock_test.go ma291_parity_test.go ma291_native_test.go
    go test -v -count=1 -run '^TestMA291UniqueLaneConfirmation$' zeros3.go ma291_stock_test.go ma291_parity_test.go

Arms 0/2 run the stock native context cover and 1 uses the candidate. The older discovery wrapper, saved as code/discovery-context_test.go.txt, expects the pinned MA288/MA290 stock context structure. Timing logs report matching repeated, mixed and distinct samples with hardware/GC noise reflected in A/A. The native fixture uses the actual read, decoder, digest and proof receipt code, with generated inputs in a disposable store.

The full pinned overlay, containing native DF46 and DF47 tests:

    go test -short -v -count=1 -run '^Test(MA291(ProductionParity|NativeContextCarry)|DF47(CtxCover|KeepRefusedForDeletedBytes|PresetKeep)|DF46.*Carry.*)$' .
    go test -race -short -v -count=1 -run '^Test(MA291(ProductionParity|NativeContextCarry)|DF47(CtxCover|KeepRefusedForDeletedBytes|PresetKeep)|DF46.*Carry.*)$' .
    go vet zeros3.go
    go build zeros3.go

There is no on-disk format or public API change.
